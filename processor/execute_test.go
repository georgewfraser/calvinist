package processor

import (
	"fmt"
	"testing"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func k(s string) []byte {
	return []byte(s)
}

func conflicts(ss ...string) []txns.Range {
	if len(ss)%2 != 0 {
		panic("len(ss) must be even")
	}
	ranges := make([]txns.Range, len(ss)/2)
	for i := 0; i < len(ss); i += 2 {
		ranges[i/2] = txns.Range{
			Since: []byte(ss[i]),
			Until: []byte(ss[i+1]),
		}
	}
	return ranges
}

func get(part *Partition, k []byte, version int64) kvs.Row {
	until := make([]byte, len(k))
	copy(until, k)
	until[len(until)-1]++
	rows := part.slice(k, until, version)
	switch len(rows) {
	case 0:
		panic(fmt.Sprint(string(k), "-", string(k), " is empty"))
	case 1:
		return rows[0]
	default:
		panic(fmt.Sprint(string(k), "-", string(k), " has", len(rows), "rows"))
	}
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
	mock := txns.NewMock(conflicts("a", "b"), conflicts("a", "b"), func(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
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
	a := get(parts[0], k("a"), txn.Number)
	if string(a.Value) != "A" {
		panic("expected A but found " + string(a.Value))
	}
}
