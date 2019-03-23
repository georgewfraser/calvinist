package processor

import (
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

func (part *Partition) conflicts(sinceTxn, untilTxn int64, reads []transactions.Range) bool {
	// TODO what if partitions are way out of sync? Need to re-shuffle old transactions?
	for i := 0; i < part.pending.size; i++ {
		txn := part.pending.get(i)
		writes := txn.txn.Number + timer.TransactionDurationNs
		if sinceTxn <= writes && writes < untilTxn {
			if transactions.Overlaps(reads, txn.txn.Writes) {
				return true
			}
		}
	}
	return false
}

func (part *Partition) anyConflicts(txn *pendingTxn) bool {
	since, until := txn.txn.Number-timer.TransactionDurationNs, txn.txn.Number
	for _, part := range part.partitions {
		if part.overlapsAny(txn.txn.Reads) && part.conflicts(since, until, txn.txn.Reads) {
			return true
		}
	}
	return false
}

func (part *Partition) checkConflicts(txn *pendingTxn) {
	txn.abortedByConflicts <- part.anyConflicts(txn)
}

func (part *Partition) collectRemoteReads(txn *pendingTxn) {
	reads := make([]kvs.Row, 0)
	version := txn.txn.Number - timer.TransactionDurationNs
	for _, key := range txn.txn.Reads {
		if part.overlaps(key) {
			reads = append(reads, part.scan(key, version)...)
		} else { // TODO make this more efficient
			for _, part := range part.partitions {
				if part.overlaps(key) {
					reads = append(reads, part.scan(key, version)...)
				}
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
	writes, abortedByData := transactions.Execute(txn.txn.Serialized, reads)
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
	part.pending.progress = txn.txn.Number
}

func (part *Partition) startExecuting() {
	for {
		// Accept waiting transactions until pending queue is full
		for len(part.incoming) > 0 && !part.pending.full() {
			next := newPendingTxn(<-part.incoming)
			go part.checkConflicts(next)
			go part.collectRemoteReads(next)
			part.pending.enq(next)
		}
		// If there is nothing to do, sleep for a bit
		if part.pending.empty() {
			time.Sleep(BatchSizeNs)
			continue
		}
		// Finish transaction that has been waiting the longest
		txn := part.pending.deq()
		part.execute(txn)
	}
}
