package processor

import (
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

// A Partition is a single process that manages a part of the keyspace.
type Partition struct {
	store             kvs.Store
	fromKey, untilKey lua.Value
	slots             []*sequencer.Slot
	partitions        []*Partition
	progress          int64
	recentBatches     cache
}

func (part *Partition) contains(key lua.Value) bool {
	return txns.LessEq(part.fromKey, key) && txns.Less(key, part.untilKey)
}

func (part *Partition) overlaps(since, until lua.Value) bool {
	return txns.Less(part.fromKey, until) && txns.Less(since, part.untilKey)
}

func (part *Partition) get(table string, key lua.Value, version int64) lua.Value {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
	return part.store.Get(table, key, version).Value
}

func (part *Partition) slice(table string, fromKey, untilKey lua.Value, version int64) []kvs.Row {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
	return part.store.Range(table, fromKey, untilKey, version)
}

// Connect to the backing key-value store
func Connect(store kvs.Store, fromKey, untilKey lua.Value, slots []*sequencer.Slot, partitions []*Partition, checkpoint int64) *Partition {
	part := Partition{
		store:      store,
		fromKey:    fromKey,
		untilKey:   untilKey,
		slots:      slots,
		partitions: partitions,
		progress:   checkpoint,
	}
	// TODO we probably need more pending transactions to allow cache.getOrLoad to block; see what happens in load testing
	todo := make(chan *pendingTxn, timer.PendingTxns)
	go part.startShuffling(checkpoint, todo)
	go part.startExecuting(todo)

	return &part
}
