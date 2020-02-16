package stats

import (
	"encoding/binary"

	hll "github.com/axiomhq/hyperloglog"
	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

func Update(store store.Interface, table int64) {
	card, cucard := collectStats(store, table)
	cat := meta.New(store)
	cat.PutTableCardinality(table, card)
	for column, card := range cucard {
		cat.PutColumnUniqueCardinality(table, column, card)
	}
}

func collectStats(store store.Interface, table int64) (card int64, cucard []int64) {
	cat := meta.New(store)
	columns, _, _, _, _ := cat.Schema(table)
	// Allocate HLL counters
	cucardEsts := make([]*hll.Sketch, len(columns))
	for i := range columns {
		cucardEsts[i] = hll.New()
	}
	// Scan the entire table
	from, until := make([]byte, 8), make([]byte, 8)
	binary.LittleEndian.PutUint64(from[:], uint64(table))
	binary.LittleEndian.PutUint64(until[:], uint64(table+1))
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: from,
		UpperBound: until,
	})
	for iter.First(); iter.Valid(); iter.Next() {
		card++
		bss := tuple.Split(iter.Value())
		for i, bs := range bss {
			if bs != nil {
				// Add bytes to HLL counter
				cucardEsts[i].Insert(bs)
			}
		}
	}
	// Convert HLL counters to cardinality estimates
	cucard = make([]int64, len(columns))
	for i := range columns {
		cucard[i] = int64(cucardEsts[i].Estimate())
	}
	return
}
