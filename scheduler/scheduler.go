package scheduler

import (
	"sync"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

type Scheduler struct {
	snapshot          int64
	store             *pebble.DB
	fromKey, untilKey []byte
	partitions        []*Scheduler
	txnQueue          *queue
	newTxnRequests    chan txns.Txn
	critical          sync.Mutex
}

func (sched *Scheduler) contains(key storage.Key) bool {
	return storage.LessEq(sched.fromKey, key.Key) && storage.Less(key.Key, sched.untilKey)
}

func (sched *Scheduler) containsAny(keys []storage.Key) bool {
	for _, key := range keys {
		if sched.contains(key) {
			return true
		}
	}
	return false
}

func (sched *Scheduler) Submit(txn txns.Txn) {
	sched.newTxnRequests <- txn
}

// Connect all schedulers in a cluster
func Connect(cfg config.Cluster) []*Scheduler {
	parts := make([]*Scheduler, len(cfg.Partitions))
	for part := 0; part < len(parts); part++ {
		parts[part] = &Scheduler{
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
