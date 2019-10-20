package processor

import (
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

// A Partition is a single process that manages a part of the keyspace.
type Partition struct {
	store             kvs.Store
	fromKey, untilKey []byte
	slots             []*sequencer.Slot
	partitions        []*Partition
	progress          int64
	recentBatches     cache
}

func (part *Partition) contains(key []byte) bool {
	return txns.LessEq(part.fromKey, key) && txns.Less(key, part.untilKey)
}

func (part *Partition) overlaps(since, until []byte) bool {
	return txns.Less(part.fromKey, until) && txns.Less(since, part.untilKey)
}

func (part *Partition) get(table string, key []byte, version int64) []byte {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
	return part.store.Get(table, key, version).Value
}

func (part *Partition) slice(table string, fromKey, untilKey []byte, version int64) []kvs.Row {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
	return part.store.Range(table, fromKey, untilKey, version)
}

// Connect to the backing key-value store
func Connect(store kvs.Store, fromKey, untilKey []byte, slots []*sequencer.Slot, partitions []*Partition, checkpoint int64) *Partition {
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
