package processor

import (
	"sync"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
)

const maxCachedBatches = timer.TxnDurationNs / timer.BatchSizeNs * 2

type cacheEntry struct {
	since int64
	batch []sequencer.Txn
}

// Ring buffer of cached batches of transactions.
type cache struct {
	sync.Mutex
	ring       [maxCachedBatches]cacheEntry
	head, size int
}

func (c *cache) getOrLoad(since int64, loader func() []sequencer.Txn) []sequencer.Txn {
	// All batch-fetching operations are serialized, to avoid fetching the same batch multiple times
	c.Lock()
	defer c.Unlock()

	// Try to find batch in existing list
	for i := 0; i < c.size; i++ {
		ii := (c.head + i) % maxCachedBatches
		next := c.ring[ii]
		if next.since == since {
			return next.batch
		}
	}

	// Fetch the batch from remote sequencers
	batch := loader()
	// If cache is full, evict one batch
	if c.size == maxCachedBatches {
		c.head = (c.head + 1) % maxCachedBatches
		c.size = c.size - 1
	}
	// Load the newest batch in the tail position
	tail := (c.head + c.size) % maxCachedBatches
	c.ring[tail] = cacheEntry{
		since: since,
		batch: batch,
	}
	c.size++

	return batch
}
