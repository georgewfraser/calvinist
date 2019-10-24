package processor

import (
	"bytes"
	"time"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

// A Partition is a single process that manages a part of the keyspace.
type Partition struct {
	store             *pebble.DB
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

func (part *Partition) wait(version int64) {
	for part.progress < version {
		time.Sleep(time.Duration(version - part.progress))
	}
}

func (part *Partition) get(table int32, key []byte, version int64) []byte {
	part.wait(version)
	sinceKey := storage.Key{
		Table:    table,
		Key:      key,
		Modified: version,
	}
	iter := part.store.NewIter(&pebble.IterOptions{
		LowerBound: sinceKey.Encode(), // Rows are in reverse order of version
	})
	if !iter.First() {
		return nil
	}
	return iter.Value()
}

func (part *Partition) slice(table int32, since, until []byte, version int64) []storage.Row {
	part.wait(version)
	sinceKey := storage.Key{
		Table:    table,
		Key:      since,
		Modified: version, // Rows are in reverse order of version
	}
	untilKey := storage.Key{
		Table:    table,
		Key:      until,
		Modified: 0, // Rows are in reverse order of version
	}
	iter := part.store.NewIter(&pebble.IterOptions{
		LowerBound: sinceKey.Encode(),
		UpperBound: untilKey.Encode(),
	})
	if !iter.First() {
		return nil
	}
	// Retain the first (most recent) row found for each key prefix
	prefix := storage.Prefix(iter.Key())
	found := []storage.Row{storage.DecodeRow(iter.Key(), iter.Value())}
	for iter.Next() {
		if !bytes.Equal(prefix, storage.Prefix(iter.Key())) {
			found = append(found, storage.DecodeRow(iter.Key(), iter.Value()))
			prefix = storage.Prefix(iter.Key())
		}
	}
	return found
}

// Connect to the backing key-value store
func Connect(store *pebble.DB, fromKey, untilKey []byte, slots []*sequencer.Slot, partitions []*Partition, checkpoint int64) *Partition {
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
