package scheduler

import (
	"sync"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/meta"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

// Partition schedules and executes all queries for a single partition.
type Partition struct {
	slot           int
	snapshot       int64
	store          *pebble.DB
	catalog        *meta.Catalog
	partitions     []*Partition
	txnQueue       *queue
	newTxnRequests chan txns.Txn
	critical       sync.Mutex
}

func (sched *Partition) contains(key storage.Key) bool {
	home := sched.catalog.Partition(key, len(sched.partitions))
	return home == sched.slot
}

func (sched *Partition) containsAny(keys []storage.Key) bool {
	for _, key := range keys {
		if sched.contains(key) {
			return true
		}
	}
	return false
}

// Connect all schedulers in a cluster
func Connect(cfg config.Cluster) []*Partition {
	parts := make([]*Partition, cfg.Partitions)
	for part := 0; part < len(parts); part++ {
		parts[part] = &Partition{
			slot:           part,
			snapshot:       cfg.Snapshot,
			store:          cfg.Store,
			catalog:        meta.Connect(cfg.Store),
			partitions:     parts,
			txnQueue:       makeQueue(cfg.MaxPendingTxns),
			newTxnRequests: make(chan txns.Txn, 1),
		}
	}
	return parts
}
