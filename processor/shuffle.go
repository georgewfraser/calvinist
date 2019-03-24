package processor

import (
	"fmt"
	"sort"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
)

type txnSorter []sequencer.Txn

func (s txnSorter) Len() int {
	return len(s)
}
func (s txnSorter) Less(i, j int) bool {
	return s[i].Number < s[j].Number
}
func (s txnSorter) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func fetchBatch(slot *sequencer.Slot, part *Partition, sinceTxn int64, out chan []sequencer.Txn) {
	untilTxn := sinceTxn + timer.BatchSizeNs
	out <- slot.Slice(sinceTxn, untilTxn, part.fromKey, part.untilKey)
}

// Fetch a single batch of transactions covering [sinceTxn, sinceTxn + BatchSizeNs) from every slot.
func (part *Partition) batch(sinceTxn int64) []sequencer.Txn {
	if sinceTxn%timer.BatchSizeNs != 0 {
		panic(fmt.Sprint(sinceTxn, "is not a batch edge"))
	}
	return part.recentBatches.getOrLoad(sinceTxn, func() []sequencer.Txn {
		// Fetch a batch of new txns from each slot
		parallel := make(chan []sequencer.Txn)
		for _, slot := range part.slots {
			go fetchBatch(slot, part, sinceTxn, parallel)
		}
		// Collect results
		combined := []sequencer.Txn{}
		for range part.slots {
			combined = append(combined, <-parallel...)
		}
		// Sort by transaction number
		sort.Sort(txnSorter(combined))
		return combined
	})
}

// Request batches of transactions including but not limited to [sinceTxn, untilTxn).
func (part *Partition) batches(sinceTxn, untilTxn int64) [][]sequencer.Txn {
	batches := [][]sequencer.Txn{}
	for since := sinceTxn - sinceTxn%timer.BatchSizeNs; since < untilTxn; since += timer.BatchSizeNs {
		batch := part.batch(since)
		batches = append(batches, batch)
	}
	return batches
}
