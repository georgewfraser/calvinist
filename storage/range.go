package storage

import (
	"bytes"

	"github.com/cockroachdb/pebble"
)

// Range stores a range of keys.
type Range struct {
	Table       int32
	From, Until []byte
}

// Less checks if x < y
func Less(x, y []byte) bool {
	return bytes.Compare(x, y) < 0
}

// LessEq checks if x <= y
func LessEq(x, y []byte) bool {
	return bytes.Compare(x, y) <= 0
}

// Overlaps checks if two ranges [x.From, x.Until) and [y.From, y.Until) overlap.
func (x Range) Overlaps(y Range) bool {
	return x.Table == y.Table && Less(x.From, y.Until) && Less(y.From, x.Until)
}

// Overlaps checks if any pair of ranges overlaps
func Overlaps(xs, ys []Range) bool {
	// TODO this can be sped up by sorting both sides
	for _, x := range xs {
		for _, y := range ys {
			if x.Overlaps(y) {
				return true
			}
		}
	}
	return false
}

func (x Range) Scan(store *pebble.DB, snapshot int64) []Row {
	sinceKey := Key{
		Table:    x.Table,
		Key:      x.From,
		Modified: snapshot, // Rows are in reverse order of version
	}
	untilKey := Key{
		Table:    x.Table,
		Key:      x.Until,
		Modified: 0, // Rows are in reverse order of version
	}
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: sinceKey.Encode(),
		UpperBound: untilKey.Encode(),
	})
	if !iter.First() {
		return nil
	}
	// Retain the first (most recent) row found for each key prefix
	var found []Row
	prefix := Prefix(iter.Key())
	found = append(found, DecodeRow(iter.Key(), iter.Value()))
	for iter.Next() {
		if !bytes.Equal(prefix, Prefix(iter.Key())) {
			found = append(found, DecodeRow(iter.Key(), iter.Value()))
			prefix = Prefix(iter.Key())
		}
	}
	return found
}
