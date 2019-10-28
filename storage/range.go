package storage

import (
	"bytes"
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

func (x Range) Contains(y Key) bool {
	return x.Table == y.Table && LessEq(x.From, y.Key) && Less(y.Key, x.Until)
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
