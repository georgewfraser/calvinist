package txns

import (
	"bytes"
)

// Range stores a range of keys.
type Range struct {
	Table        string
	Since, Until []byte
}

// Less checks if x < y
func Less(x, y []byte) bool {
	return bytes.Compare(x, y) < 0
}

// LessEq checks if x <= y
func LessEq(x, y []byte) bool {
	return bytes.Compare(x, y) <= 0
}

// Overlaps checks if two ranges [x.Since, x.Until) and [y.Since, y.Until) overlap.
func (x Range) Overlaps(y Range) bool {
	return x.Table == y.Table && Less(x.Since, y.Until) && Less(y.Since, x.Until)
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
