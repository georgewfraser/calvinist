package scheduler

import (
	"sort"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/txns"
)

type Scheduler struct {
	fromKey, untilKey []byte
	slots             []*sequencer.Slot
}

// Connect to nSlots sequencers
func Connect(fromKey, untilKey []byte, slots []*sequencer.Slot) *Scheduler {
	return &Scheduler{
		fromKey:  fromKey,
		untilKey: untilKey,
		slots:    slots,
	}
}

// Fetch a batch of transactions from all schedulers
func (sched *Scheduler) Fetch(untilTxn int64) []txns.Txn {
	var result []txns.Txn
	for _, slot := range sched.slots {
		slice := slot.Slice(untilTxn, sched.fromKey, sched.untilKey)
		result = append(result, slice...)
	}
	sort.Sort(txnSorter(result))
	return result
}

type txnSorter []txns.Txn

func (s txnSorter) Len() int {
	return len(s)
}
func (s txnSorter) Less(i, j int) bool {
	return s[i].Number < s[j].Number
}
func (s txnSorter) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
