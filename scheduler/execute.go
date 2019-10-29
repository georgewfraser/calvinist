package scheduler

import (
	"github.com/georgewfraser/hobbes/storage"
)

func (part *Partition) execute(txn *pendingTxn) {
	for _, part := range part.partitions {
		// TODO this isn't realistic---remote reads will need to be done over RPC
		if part.containsAny(txn.txn.ReadSet()) || part.containsAny(txn.txn.WriteSet()) {
			go part.doReads(txn)
			txn.nReads++
		}
	}
	reads := txn.collectAllReads()
	writes, abort := txn.txn.Execute(cachedReads(reads))
	if !abort {
		part.applyLocalWrites(writes)
	}
}

func (part *Partition) doReads(txn *pendingTxn) {
	var reads []storage.Row
	for _, key := range txn.txn.ReadSet() {
		if !part.contains(key) {
			continue
		}
		reads = append(reads, storage.Get(part.store, key))
	}
	for _, key := range txn.txn.WriteSet() {
		if !part.contains(key) {
			continue
		}
		reads = append(reads, storage.Get(part.store, key))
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

func (part *Partition) applyLocalWrites(writes []storage.Row) {
	for _, row := range writes {
		if part.contains(row.Key) {
			storage.Put(part.store, row)
		}
	}
}
