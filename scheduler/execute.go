package scheduler

import (
	"github.com/georgewfraser/hobbes/storage"
)

func (sched *Scheduler) execute(txn *pendingTxn) {
	for _, part := range sched.partitions {
		// TODO this isn't realistic---remote reads will need to be done over RPC
		if sched.containsAny(txn.txn.ReadSet()) {
			go part.doReads(txn)
			txn.nReads++
		}
	}
	reads := txn.collectAllReads()
	writes, abort := txn.txn.Execute(cachedReads(reads))
	if !abort {
		sched.applyLocalWrites(writes)
	}
}

func (sched *Scheduler) doReads(txn *pendingTxn) {
	var reads []storage.Row
	for _, key := range txn.txn.ReadSet() {
		if !sched.contains(key) {
			continue
		}
		reads = append(reads, storage.Get(sched.store, key))
	}
	for _, key := range txn.txn.WriteSet() {
		if !sched.contains(key) {
			continue
		}
		reads = append(reads, storage.Get(sched.store, key))
	}
	txn.reads <- reads
}

func (txn *pendingTxn) collectAllReads() []storage.Row {
	var reads []storage.Row
	for i := 0; i < txn.nReads; i++ {
		reads = append(reads, <-txn.reads...)
	}
	return reads
}

func (sched *Scheduler) applyLocalWrites(writes []storage.Row) {
	for _, row := range writes {
		if sched.contains(row.Key) {
			storage.Put(sched.store, row)
		}
	}
}
