package processor

import (
	"sort"

	"github.com/georgewfraser/hobbes/sequencer"
)

// BatchSizeNs is the length of each transaction processing batch in nanoseconds
const BatchSizeNs = 10 * 1000 * 1000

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

// Fetch a single batch of transactions covering [sinceTxn, sinceTxn + BatchSizeNs) from every slot.
func (part *Partition) batch(sinceTxn int64) []sequencer.Txn {
	// TODO keep recent batches in LRU cache
	// Fetch a batch of new txns from each slot
	untilTxn := sinceTxn + BatchSizeNs
	batch := []sequencer.Txn{}
	for _, slot := range part.slots {
		slotBatch := slot.Slice(sinceTxn, untilTxn, part.fromKey, part.untilKey)
		batch = append(batch, slotBatch...)
	}
	// Sort by transaction number
	sort.Sort(txnSorter(batch))
	return batch
}

// Request batches of transactions including but not limited to [sinceTxn, untilTxn).
func (part *Partition) batches(sinceTxn, untilTxn int64) [][]sequencer.Txn {
	batches := [][]sequencer.Txn{}
	for since := sinceTxn - sinceTxn%BatchSizeNs; since < untilTxn; since += BatchSizeNs {
		batch := part.batch(since)
		batches = append(batches, batch)
	}
	return batches
}
