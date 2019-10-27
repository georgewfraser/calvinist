package scheduler

import (
	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/storage"
)

type Scheduler struct {
	snapshot          int64
	store             *pebble.DB
	fromKey, untilKey []byte
	partitions        []*Scheduler
	locks             lockManager
}

func (sched *Scheduler) contains(key []byte) bool {
	return storage.LessEq(sched.fromKey, key) && storage.Less(key, sched.untilKey)
}

func (sched *Scheduler) overlaps(since, until []byte) bool {
	return storage.Less(sched.fromKey, until) && storage.Less(since, sched.untilKey)
}

func (sched *Scheduler) keys(table int32, from, until []byte, snapshot int64) []storage.Key {
	return storage.Keys(sched.store, table, from, until, snapshot)
}

func (sched *Scheduler) scan(table int32, from, until []byte, snapshot int64) []storage.Row {
	return storage.Scan(sched.store, table, from, until, snapshot)
}

func (sched *Scheduler) get(table int32, key []byte, snapshot int64) []byte {
	return storage.Get(sched.store, table, key, snapshot)
}

// Connect all schedulers in a cluster
func Connect(cfg config.Cluster) []*Scheduler {
	parts := make([]*Scheduler, len(cfg.Partitions))
	for part := 0; part < len(parts); part++ {
		parts[part] = &Scheduler{
			snapshot:   cfg.Snapshot,
			store:      cfg.Store,
			fromKey:    cfg.Partitions[part].From,
			untilKey:   cfg.Partitions[part].Until,
			partitions: parts,
			locks:      make(lockManager),
		}
	}
	return parts
}
