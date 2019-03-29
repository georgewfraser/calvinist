package processor

import (
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

type pendingTxn struct {
	sequencer.OrderedTxn
	remoteReads        chan []kvs.Row
	abortedByConflicts chan bool
}

func (part *Partition) overlaps(keys txns.Range) bool {
	return txns.Range{Table: keys.Table, Since: part.fromKey, Until: part.untilKey}.Overlaps(keys)
}

func (part *Partition) overlapsAny(keys []txns.Range) bool {
	for _, key := range keys {
		if part.overlaps(key) {
			return true
		}
	}
	return false
}

func doRemoteConflict(part *Partition, sinceTxn, untilTxn int64, reads []txns.Range, parallel chan bool) {
	for _, batch := range part.batches(sinceTxn, untilTxn) {
		for _, txn := range batch {
			if sinceTxn <= txn.Number && txn.Number < untilTxn {
				if txns.Overlaps(reads, txn.Writes()) {
					parallel <- true
					return
				}
			}
		}
	}
	parallel <- false
}

func (part *Partition) checkConflicts(txn sequencer.OrderedTxn, abortedByConflicts chan bool) {
	// Read remote partitions asynchronously and in parallel
	since, until := txn.Number-timer.TxnDurationNs, txn.Number
	parallel := make(chan bool)
	forks := 0
	for _, part := range part.partitions {
		if part.overlapsAny(txn.Reads()) {
			go doRemoteConflict(part, since, until, txn.Reads(), parallel)
			forks++
		}
	}
	// Wait for all remote partitions to check for conflicts
	combined := false
	for i := 0; i < forks; i++ {
		if <-parallel {
			combined = true
		}
	}
	abortedByConflicts <- combined
}

func doRemoteRead(part *Partition, keys txns.Range, version int64, parallel chan []kvs.Row) {
	parallel <- part.slice(keys.Table, keys.Since, keys.Until, version)
}

func (part *Partition) collectRemoteReads(txn sequencer.OrderedTxn, remoteReads chan []kvs.Row) {
	// Read remote partitions asynchronously and in parallel
	version := txn.Number - timer.TxnDurationNs
	parallel := make(chan []kvs.Row)
	forks := 0
	for _, key := range txn.Reads() {
		for _, part := range part.partitions {
			if part.overlaps(key) {
				go doRemoteRead(part, key, version, parallel)
				forks++
			}
		}
	}
	// Wait for all remote reads to arrive
	combined := []kvs.Row{}
	for i := 0; i < forks; i++ {
		combined = append(combined, <-parallel...)
	}
	remoteReads <- combined
}

func (part *Partition) execute(txn *pendingTxn) {
	// Did any partition detect conflicts?
	if <-txn.abortedByConflicts {
		return
	}
	// Wait for remote reads to arrive.
	// Because of the delay between the read version and the write version,
	// they should already have arrived and this should rarely block.
	reads := <-txn.remoteReads
	// TODO upstream?
	rereads := make([]txns.Row, len(reads))
	for i, row := range reads {
		rereads[i] = txns.Row{
			Table: row.Table,
			Key:   row.Key,
			Value: row.Value,
		}
	}
	// Execute transaction logic.
	// This is the rate-limiting step!
	writes, abortedByData := txn.Execute(rereads)
	if abortedByData {
		return
	}
	// Flush buffered writes to memory immediately,
	// to durable storage asynchronously.
	for _, row := range writes {
		if part.contains(row.Key) {
			part.store.PutAsync(row.Table, row.Key, row.Value, txn.Number)
			part.store.Expire(row.Table, row.Key, txn.Number-1, time.Now().Add(timer.RetainHistory))
		}
	}
	part.progress = txn.Number
}

func (part *Partition) startShuffling(checkpoint int64, todo chan *pendingTxn) {
	for since := checkpoint - checkpoint%timer.BatchSizeNs; true; since += timer.BatchSizeNs {
		for _, txn := range part.batch(since) {
			// Check if transaction was aborted by conflicts on any partition
			abortedByConflicts := make(chan bool)
			go part.checkConflicts(txn, abortedByConflicts)
			// Collect remote reads
			remoteReads := make(chan []kvs.Row)
			go part.collectRemoteReads(txn, remoteReads)
			// Put transaction in a queue of length timer.PendingTxns.
			// When the database is under load, this should be long enough for collectRemoteReads(_) to complete,
			// so when we come back to this transaction it will be ready to execute.
			todo <- &pendingTxn{
				OrderedTxn:         txn,
				remoteReads:        remoteReads,
				abortedByConflicts: abortedByConflicts,
			}
		}
	}
}

func (part *Partition) startExecuting(todo chan *pendingTxn) {
	for {
		txn := <-todo
		part.execute(txn)
	}
}
