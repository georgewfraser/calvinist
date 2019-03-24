package processor

import (
	"bytes"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
)

// A Partition is a single process that manages a part of the keyspace.
type Partition struct {
	store             kvs.Table
	fromKey, untilKey []byte
	slots             []*sequencer.Slot
	partitions        []*Partition
	progress          int64
	recentBatches     cache
}

func (part *Partition) contains(key []byte) bool {
	return bytes.Compare(part.fromKey, key) <= 0 && bytes.Compare(key, part.untilKey) < 0
}

func (part *Partition) slice(fromKey, untilKey []byte, version int64) []kvs.Row {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
	return part.store.Scan(fromKey, untilKey, version)
}

// Connect to the backing key-value store
func Connect(store kvs.Table, fromKey, untilKey []byte, slots []*sequencer.Slot, partitions []*Partition, checkpoint int64) *Partition {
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
