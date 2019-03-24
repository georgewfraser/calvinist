package processor

import (
	"sync"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
)

const maxCachedBatches = timer.TxnDurationNs/timer.BatchSizeNs*2 + 1

type cacheEntry struct {
	since int64
	batch []sequencer.OrderedTxn
}

// Ring buffer of cached batches of transactions.
type cache struct {
	sync.Mutex
	ring       [maxCachedBatches]cacheEntry
	head, size int
}

func (c *cache) getOrLoad(since int64, loader func() []sequencer.OrderedTxn) []sequencer.OrderedTxn {
	// All batch-fetching operations are serialized, to avoid fetching the same batch multiple times.
	// Fetches originate from startShuffling(_), which fetches the most recent batch and adds it to the todo queue.
	// Fetches also originate from checkConflicts(_), which checks recent batches for conflicts with the transaction we are trying to commit.
	// During normal operation, checkConflicts(_) calls should never block, because the relevant batches are still in the cache from startShuffling(_).
	// During recovery, checkConflicts(_) calls from the recovering partition will block.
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
	// Return the just-loaded batch
	return batch
}
