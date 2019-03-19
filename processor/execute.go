package processor

import (
	"bytes"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

func overlaps(reads, writes [][]byte) bool {
	var i, j int
	for {
		if i == len(reads) || j == len(writes) {
			return false
		}
		switch bytes.Compare(reads[i], writes[j]) {
		case 0:
			return true
		case -1:
			i++
		case 1:
			j++
		default:
			panic("impossible!")
		}
	}
}

func (part *Partition) conflicts(sinceTxn, untilTxn int64, reads [][]byte) bool {
	// TODO what if partitions are way out of sync?
	for i := 0; i < part.pending.size; i++ {
		txn := part.pending.get(i)
		writes := txn.Number + timer.TargetExecutionTimeNs
		if sinceTxn <= writes && writes < untilTxn {
			if overlaps(reads, txn.WriteSet) {
				return true
			}
		}
	}
	return false
}

func (part *Partition) anyConflicts(txn *pendingTxn) bool {
	since, until := txn.Number-timer.TransactionDurationNs, txn.Number
	for _, part := range part.partitions {
		if part.containsAny(txn.ReadSet) && part.conflicts(since, until, txn.ReadSet) {
			return true
		}
	}
	return false
}

func (part *Partition) checkConflicts(txn *pendingTxn) {
	txn.AbortedByConflicts <- part.anyConflicts(txn)
}

func (part *Partition) collectRemoteReads(txn *pendingTxn) {
	reads := make([]kvs.Row, len(txn.ReadSet))
	version := txn.Number - timer.TransactionDurationNs
	for i, key := range txn.ReadSet {
		if part.contains(key) {
			reads[i] = part.get(key, version)
		} else { // TODO make this more efficient
			for _, part := range part.partitions {
				if part.contains(key) {
					reads[i] = part.get(key, version)
				}
			}
		}
	}
	txn.RemoteReads <- reads
}

func (part *Partition) execute(txn *pendingTxn) {
	// Did any partition detect conflicts?
	if <-txn.AbortedByConflicts {
		return
	}
	// Wait for remote reads to arrive.
	// Because of the delay between the read version and the write version,
	// they should already have arrived and this should rarely block.
	reads := <-txn.RemoteReads
	// Execute transaction logic.
	// This is the rate-limiting step!
	writes, abortedByData := transactions.Execute(txn.Serialized, reads)
	if abortedByData {
		return
	}
	// Flush buffered writes to memory immediately,
	// to durable storage asynchronously.
	for _, row := range writes {
		if part.contains(row.Key) {
			part.store.PutAsync(row.Key, row.Value, txn.Number)
			part.store.Expire(row.Key, txn.Number-1, time.Now().Add(timer.RetainHistory))
		}
	}
	part.pending.progress = txn.Number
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
