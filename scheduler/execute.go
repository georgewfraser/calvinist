package scheduler

import (
	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

type pendingTxn struct {
	txn                         txns.Txn
	parent                      *Scheduler
	localReads, remoteReads     chan []storage.Row
	nRemoteReads                int
	sharedLocks, exclusiveLocks []storage.Key
}

func (sched *Scheduler) Execute(batch []txns.Txn) {
	for _, txn := range batch {
		pending := pendingTxn{
			txn:         txn,
			parent:      sched,
			localReads:  make(chan []storage.Row),
			remoteReads: make(chan []storage.Row),
		}
		pending.acquireLocks()
		go pending.executeAsync()
	}
}

func (txn *pendingTxn) acquireLocks() {
	// Find all keys in the locked ranges that actually exist
	for _, keys := range txn.txn.Reads() {
		found := txn.parent.keys(keys.Table, keys.From, keys.Until, txn.txn.Number)
		txn.sharedLocks = append(txn.sharedLocks, found...)
	}
	for _, keys := range txn.txn.Writes() {
		found := txn.parent.keys(keys.Table, keys.From, keys.Until, txn.txn.Number)
		txn.exclusiveLocks = append(txn.exclusiveLocks, found...)
	}
	// Lock keys individually
	for _, key := range txn.sharedLocks {
		txn.parent.locks.Lock(key, txn.txn.Number)
	}
	for _, key := range txn.exclusiveLocks {
		txn.parent.locks.Lock(key, txn.txn.Number)
	}
}

func (txn *pendingTxn) executeAsync() {
	go txn.performLocalReads()
	txn.fetchRemoteReads()
	reads := txn.collectAllReads()
	writes, abort := txn.txn.Execute(cachedReads(reads))
	if !abort {
		txn.applyLocalWrites(writes)
	}
	txn.releaseLocks()
}

func (txn *pendingTxn) performLocalReads() {
	var reads []storage.Row
	ranges := txn.txn.Reads()
	for _, keys := range ranges {
		if !txn.parent.overlaps(keys.From, keys.Until) {
			continue
		}
		rows := txn.parent.scan(keys.Table, keys.From, keys.Until, txn.txn.Number)
		reads = append(reads, rows...)
	}
	txn.localReads <- reads
}

func (txn *pendingTxn) fetchRemoteReads() {
	ranges := txn.txn.Reads()
	for _, keys := range ranges {
		if txn.parent.overlaps(keys.From, keys.Until) {
			continue
		}
		for _, part := range txn.parent.partitions {
			go txn.fetchOnePartitionRemoteReads(part, keys)
			txn.nRemoteReads++
		}
	}
}

func (txn *pendingTxn) fetchOnePartitionRemoteReads(part *Scheduler, keys storage.Range) {
	var reads []storage.Row
	rows := part.scan(keys.Table, keys.From, keys.Until, txn.txn.Number)
	reads = append(reads, rows...)
	txn.remoteReads <- reads
}

func (txn *pendingTxn) collectAllReads() []storage.Row {
	var reads []storage.Row
	reads = append(reads, <-txn.localReads...)
	for i := 0; i < txn.nRemoteReads; i++ {
		reads = append(reads, <-txn.remoteReads...)
	}
	return reads
}

var writeAsync = pebble.WriteOptions{
	Sync: false,
}

func (txn *pendingTxn) applyLocalWrites(writes []txns.Write) {
	for _, row := range writes {
		if txn.parent.contains(row.Key) {
			key := storage.Key{
				Table:    row.Table,
				Key:      row.Key,
				Modified: txn.txn.Number,
			}
			txn.parent.store.Set(key.Encode(), row.Value, &writeAsync)
		}
	}
}

func (txn *pendingTxn) releaseLocks() {
	// Unlock the same keys we locked at the beginning of the transaction
	for _, key := range txn.sharedLocks {
		txn.parent.locks.Unlock(key, txn.txn.Number)
	}
	for _, key := range txn.exclusiveLocks {
		txn.parent.locks.Unlock(key, txn.txn.Number)
	}
}
