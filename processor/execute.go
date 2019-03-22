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
		writes := txn.number + timer.TargetExecutionTimeNs
		if sinceTxn <= writes && writes < untilTxn {
			if overlaps(reads, txn.writeSet) {
				return true
			}
		}
	}
	return false
}

func (part *Partition) anyConflicts(txn *pendingTxn) bool {
	since, until := txn.number-timer.TransactionDurationNs, txn.number
	for _, part := range part.partitions {
		if part.containsAny(txn.readSet) && part.conflicts(since, until, txn.readSet) {
			return true
		}
	}
	return false
}

func (part *Partition) checkConflicts(txn *pendingTxn) {
	txn.abortedByConflicts <- part.anyConflicts(txn)
}

func (part *Partition) collectRemoteReads(txn *pendingTxn) {
	reads := make([]kvs.Row, len(txn.readSet))
	version := txn.number - timer.TransactionDurationNs
	for i, key := range txn.readSet {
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
	writes, abortedByData := transactions.Execute(txn.serialized, reads)
	if abortedByData {
		return
	}
	// Flush buffered writes to memory immediately,
	// to durable storage asynchronously.
	for _, row := range writes {
		if part.contains(row.Key) {
			part.store.PutAsync(row.Key, row.Value, txn.number)
			part.store.Expire(row.Key, txn.number-1, time.Now().Add(timer.RetainHistory))
		}
	}
	part.pending.progress = txn.number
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
