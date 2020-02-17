package stats

import (
	"bytes"
	"encoding/binary"
	"io"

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
	schema := cat.Schema(table)
	// Allocate HLL counters
	cucardEsts := make([]*hll.Sketch, len(schema.Names))
	for i := range cucardEsts {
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
		key := bytes.NewReader(iter.Key())
		key.Seek(8, io.SeekStart)
		for _, i := range schema.KeyColumns() {
			cucardEsts[i].Insert(schema.Types[i].UnmarshalBytes(key))
		}
		value := bytes.NewReader(iter.Value())
		for value.Len() > 0 {
			i := tuple.UnmarshalKey(value)
			cucardEsts[i].Insert(schema.Types[i].UnmarshalBytes(value))
		}
	}
	// Convert HLL counters to cardinality estimates
	cucard = make([]int64, len(cucardEsts))
	for i, est := range cucardEsts {
		cucard[i] = int64(est.Estimate())
	}
	return
}
