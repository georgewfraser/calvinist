package processor

import (
	"fmt"
	"testing"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func get(part *Partition, k string, version int64) storage.Row {
	until := k + " "
	rows := part.slice(1, []byte(k), []byte(until), version)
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
	sequencer.LaunchEmbeddedEtcd()
	checkpoint := timer.Now(0)
	store := storage.CreateTestDb()
	// Create sequencers
	slots := []*sequencer.Slot{
		sequencer.Connect(0, checkpoint),
	}
	// Create processors
	parts := []*Partition{nil}
	parts[0] = Connect(store, []byte("a"), []byte("z"), slots, parts, checkpoint)
	// Prepopulate
	key := storage.Key{
		Table:    1,
		Key:      []byte("a"),
		Modified: checkpoint - timer.TxnDurationNs,
	}
	value := []byte("a")
	store.Set(key.Encode(), value, nil)
	// Submit one transaction
	number := slots[0].Submit(txns.ReadWriteAB)
	// Wait for transaction to write
	a := get(parts[0], "a", number)
	if string(a.Value) != "A" {
		t.Error("expected A but found " + string(a.Value))
	}
}
