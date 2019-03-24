package processor

import (
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

type pendingTxn struct {
	txn                sequencer.Txn
	remoteReads        chan []kvs.Row
	abortedByConflicts chan bool
}

func newPendingTxn(txn sequencer.Txn) *pendingTxn {
	return &pendingTxn{
		txn:                txn,
		remoteReads:        make(chan []kvs.Row),
		abortedByConflicts: make(chan bool),
	}
}

func (part *Partition) overlaps(keys txns.Range) bool {
	return txns.Range{Since: part.fromKey, Until: part.untilKey}.Overlaps(keys)
}

func (part *Partition) overlapsAny(keys []txns.Range) bool {
	for _, key := range keys {
		if part.overlaps(key) {
			return true
		}
	}
	return false
}

func (part *Partition) conflicts(sinceTxn, untilTxn int64, reads []txns.Range) bool {
	if !part.overlapsAny(reads) {
		return false
	}
	for _, batch := range (*Partition)(part).batches(sinceTxn, untilTxn) {
		// TODO could do binary search to find start and end of batch
		for _, txn := range batch {
			if sinceTxn <= txn.Number && txn.Number < untilTxn {
				if txns.Overlaps(reads, txn.Writes) {
					return true
				}
			}
		}
	}
	return false
}

func (part *Partition) checkConflicts(txn *pendingTxn) {
	since, until := txn.txn.Number-timer.TxnDurationNs, txn.txn.Number
	for _, part := range part.partitions {
		if part.conflicts(since, until, txn.txn.Reads) {
			txn.abortedByConflicts <- true
			return
		}
	}
	txn.abortedByConflicts <- false
}

func (part *Partition) collectRemoteReads(txn *pendingTxn) {
	reads := make([]kvs.Row, 0)
	version := txn.txn.Number - timer.TxnDurationNs
	for _, key := range txn.txn.Reads {
		for _, part := range part.partitions {
			if part.overlaps(key) {
				reads = append(reads, part.slice(key.Since, key.Until, version)...)
			}
		}
	}
	txn.remoteReads <- reads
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
	writes, abortedByData := txns.Execute(txn.txn.Serialized, reads)
	if abortedByData {
		return
	}
	// Flush buffered writes to memory immediately,
	// to durable storage asynchronously.
	for _, row := range writes {
		if part.contains(row.Key) {
			part.store.PutAsync(row.Key, row.Value, txn.txn.Number)
			part.store.Expire(row.Key, txn.txn.Number-1, time.Now().Add(timer.RetainHistory))
		}
	}
	part.progress = txn.txn.Number
}

func (part *Partition) startShuffling(checkpoint int64, todo chan *pendingTxn) {
	for since := checkpoint - checkpoint%BatchSizeNs; true; since += BatchSizeNs {
		for _, txn := range part.batch(since) {
			next := newPendingTxn(txn)
			go part.checkConflicts(next)
			go part.collectRemoteReads(next)
			// todo is a queue of length timer.PendingTxns, to allow time for remote reads to complete.
			todo <- next
		}
	}
}

func (part *Partition) startExecuting(todo chan *pendingTxn) {
	for {
		txn := <-todo
		part.execute(txn)
	}
}
