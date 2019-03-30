package processor

import (
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

type pendingTxn struct {
	sequencer.Txn
	remoteReads        chan remoteReads
	abortedByConflicts chan bool
}

type remoteReads []kvs.Row

func (rows remoteReads) Get(table string, key lua.Value) lua.Value {
	for _, row := range rows {
		if row.Table == table && row.Key == key {
			return row.Value
		}
	}
	return nil
}
func (rows remoteReads) Range(table string, since, until lua.Value) []kvs.Row {
	var acc []kvs.Row
	for _, row := range rows {
		if row.Table == table && txns.LessEq(since, row.Key) && txns.Less(row.Key, until) {
			acc = append(acc, row)
		}
	}
	return acc
}

func (part *Partition) overlapsAny(keys []txns.Range) bool {
	for _, r := range keys {
		if part.overlaps(r.Since, r.Until) {
			return true
		}
	}
	return false
}

func doRemoteConflict(part *Partition, sinceTxn, untilTxn int64, reads []txns.Range, parallel chan bool) {
	for _, batch := range part.batches(sinceTxn, untilTxn) {
		for _, txn := range batch {
			if sinceTxn <= txn.Number && txn.Number < untilTxn {
				if txns.Overlaps(reads, txns.Writes(txn.Source)) {
					parallel <- true
					return
				}
			}
		}
	}
	parallel <- false
}

func (part *Partition) checkConflicts(txn sequencer.Txn, abortedByConflicts chan bool) {
	// Read remote partitions asynchronously and in parallel
	since, until := txn.Number-timer.TxnDurationNs, txn.Number
	parallel := make(chan bool)
	forks := 0
	for _, part := range part.partitions {
		if part.overlapsAny(txns.Reads(txn.Source)) {
			go doRemoteConflict(part, since, until, txns.Reads(txn.Source), parallel)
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

func (part *Partition) collectRemoteReads(txn sequencer.Txn, remoteReads chan remoteReads) {
	// Read remote partitions asynchronously and in parallel
	version := txn.Number - timer.TxnDurationNs
	parallel := make(chan []kvs.Row)
	forks := 0
	reads := txns.Reads(txn.Source)
	for _, r := range reads {
		for _, part := range part.partitions {
			if part.overlaps(r.Since, r.Until) {
				go doRemoteRead(part, r, version, parallel)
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
	// Execute transaction logic.
	// This is the rate-limiting step!
	writes, abortedByData := txns.Execute(txn.Source, reads)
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
			remoteReads := make(chan remoteReads)
			go part.collectRemoteReads(txn, remoteReads)
			// Put transaction in a queue of length timer.PendingTxns.
			// When the database is under load, this should be long enough for collectRemoteReads(_) to complete,
			// so when we come back to this transaction it will be ready to execute.
			todo <- &pendingTxn{
				Txn:                txn,
				remoteReads:        remoteReads,
				abortedByConflicts: abortedByConflicts,
			}
		}
	}
}

func (part *Partition) startExecuting(todo chan *pendingTxn) {
	for {
		txn := <-todo
		go part.execute(txn)
	}
}
