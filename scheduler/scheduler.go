package scheduler

import (
	"sync"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

// Partition schedules and executes all queries for a single partition.
type Partition struct {
	snapshot          int64
	store             *pebble.DB
	fromKey, untilKey []byte
	partitions        []*Partition
	txnQueue          *queue
	newTxnRequests    chan txns.Txn
	critical          sync.Mutex
}

func (sched *Partition) contains(key storage.Key) bool {
	return storage.LessEq(sched.fromKey, key.Key) && storage.Less(key.Key, sched.untilKey)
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
	parts := make([]*Partition, len(cfg.Partitions))
	for part := 0; part < len(parts); part++ {
		parts[part] = &Partition{
			snapshot:       cfg.Snapshot,
			store:          cfg.Store,
			fromKey:        cfg.Partitions[part].From,
			untilKey:       cfg.Partitions[part].Until,
			partitions:     parts,
			txnQueue:       makeQueue(cfg.MaxPendingTxns),
			newTxnRequests: make(chan txns.Txn, 1),
		}
	}
	return parts
}
