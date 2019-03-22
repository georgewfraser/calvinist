package processor

import (
	"testing"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

func k(s string) []byte {
	return []byte(s)
}

func conflicts(ss ...string) []transactions.Range {
	if len(ss)%2 != 0 {
		panic("len(ss) must be even")
	}
	ranges := make([]transactions.Range, len(ss)/2)
	for i := 0; i < len(ss); i += 2 {
		ranges[i/2] = transactions.Range{
			Since: []byte(ss[i]),
			Until: []byte(ss[i+1]),
		}
	}
	return ranges
}

func TestSingleUpdate(t *testing.T) {
	checkpoint := timer.Now(0)
	store := kvsmock.Mem()
	// Create sequencers
	slots := []*sequencer.Slot{
		sequencer.Connect(store, 0, checkpoint),
	}
	// Create processors
	parts := []*Partition{nil}
	parts[0] = Connect(store, k("a"), k("z"), slots, parts, checkpoint)
	// Prepopulate
	store.Put(k("a"), k("a"), checkpoint)
	// Submit one transaction
	mock := transactions.NewMock(conflicts("a", "b"), conflicts("a", "b"), func(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
		writes = []kvs.Row{
			kvs.Row{
				Key:   k("a"),
				Value: k("A"),
			},
		}
		return
	})
	txn := slots[0].Submit(mock)
	// Wait for transaction to write
	a := parts[0].get(k("a"), txn.Number)
	if string(a.Value) != "A" {
		panic("expected A but found " + string(a.Value))
	}
}
