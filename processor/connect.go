package processor

import (
	"bytes"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

// A Partition is a single process that manages a part of the keyspace.
type Partition struct {
	store             kvs.Table
	fromKey, untilKey []byte
	slots             []*sequencer.Slot
	partitions        []*Partition
	incoming          chan sequencer.Transaction
	pending           queue
}

func (part *Partition) contains(key []byte) bool {
	return bytes.Compare(part.fromKey, key) <= 0 && bytes.Compare(key, part.untilKey) < 0
}

func (part *Partition) overlaps(keys transactions.Range) bool {
	return transactions.Range{Since: part.fromKey, Until: part.untilKey}.Overlaps(keys)
}

func (part *Partition) overlapsAny(keys []transactions.Range) bool {
	for _, key := range keys {
		if part.overlaps(key) {
			return true
		}
	}
	return false
}

func (part *Partition) get(key []byte, version int64) kvs.Row {
	part.pending.wait(version)
	return part.store.Get(key, version)
}

func (part *Partition) scan(key transactions.Range, version int64) []kvs.Row {
	part.pending.wait(version)
	return part.store.Scan(key.Since, key.Until, version)
}

// Connect to the backing key-value store
func Connect(store kvs.Table, fromKey, untilKey []byte, slots []*sequencer.Slot, partitions []*Partition, checkpoint int64) *Partition {
	part := Partition{
		store:      store,
		fromKey:    fromKey,
		untilKey:   untilKey,
		slots:      slots,
		partitions: partitions,
		incoming:   make(chan sequencer.Transaction, timer.MaxPendingTransactions),
		pending: queue{
			progress: checkpoint,
		},
	}
	go part.startShuffling(checkpoint)
	go part.startExecuting()

	return &part
}
