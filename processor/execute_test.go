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

func ks(ss ...string) [][]byte {
	bs := make([][]byte, len(ss))
	for i, s := range ss {
		bs[i] = []byte(s)
	}
	return bs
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
	mock := transactions.NewMock(ks("a"), ks("a"), func(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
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
