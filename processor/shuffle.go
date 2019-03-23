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

func (part *Partition) startShuffling(sinceTxn int64) {
	for {
		// Fetch a batch of new txns from each slot
		untilTxn := sinceTxn + BatchSizeNs
		batch := []sequencer.Txn{}
		for _, slot := range part.slots {
			slotBatch := slot.Slice(sinceTxn, untilTxn, part.fromKey, part.untilKey)
			batch = append(batch, slotBatch...)
		}
		// Execute all txns in order
		sort.Sort(txnSorter(batch))
		for _, txn := range batch {
			part.incoming <- txn
		}
		sinceTxn = untilTxn
	}
}
