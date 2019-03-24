package txns

import "bytes"

// Range stores a range of keys.
type Range struct {
	Since, Until []byte
}

// Overlaps checks if two ranges [x.Since, x.Until) and [y.Since, y.Until) overlap.
func (x Range) Overlaps(y Range) bool {
	return bytes.Compare(x.Since, y.Until) < 0 && bytes.Compare(y.Since, x.Until) < 0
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
