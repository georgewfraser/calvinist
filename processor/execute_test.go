package processor

import (
	"fmt"
	"testing"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func conflicts(ss ...string) []txns.Range {
	if len(ss)%2 != 0 {
		panic("len(ss) must be even")
	}
	ranges := make([]txns.Range, len(ss)/2)
	for i := 0; i < len(ss); i += 2 {
		ranges[i/2] = txns.Range{
			Since: lua.String(ss[i]),
			Until: lua.String(ss[i+1]),
		}
	}
	return ranges
}

func get(part *Partition, k string, version int64) kvs.Row {
	until := k + " "
	rows := part.slice(lua.String(k), lua.String(until), version)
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
	store := mocks.Kvs()
	// Create sequencers
	slots := []*sequencer.Slot{
		sequencer.Connect(store, 0, checkpoint),
	}
	// Create processors
	parts := []*Partition{nil}
	parts[0] = Connect(store, lua.String("a"), lua.String("z"), slots, parts, checkpoint)
	// Prepopulate
	store.Put(lua.String("a"), lua.String("a"), checkpoint)
	// Submit one transaction
	mock := txns.New(txns.ReadWriteAB)
	txn := slots[0].Submit(mock)
	// Wait for transaction to write
	a := get(parts[0], "a", txn.Number)
	if string(a.Value.(lua.String)) != "A" {
		t.Error("expected A but found " + string(a.Value.(lua.String)))
	}
}
