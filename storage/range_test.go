package storage

import (
	"testing"
)

func TestOverlaps(t *testing.T) {
	a := []byte("a")
	b := []byte("b")
	c := []byte("c")
	d := []byte("d")
	if !(Range{From: a, Until: b}).Overlaps(Range{From: a, Until: b}) {
		t.Fail()
	}
	if !(Range{From: a, Until: d}).Overlaps(Range{From: a, Until: b}) {
		t.Fail()
	}
	if !(Range{From: a, Until: d}).Overlaps(Range{From: b, Until: c}) {
		t.Fail()
	}
	if !(Range{From: a, Until: d}).Overlaps(Range{From: c, Until: d}) {
		t.Fail()
	}
	if !(Range{From: a, Until: c}).Overlaps(Range{From: b, Until: d}) {
		t.Fail()
	}
	if (Range{From: a, Until: c}).Overlaps(Range{From: c, Until: d}) {
		t.Fail()
	}
	if (Range{From: a, Until: b}).Overlaps(Range{From: b, Until: d}) {
		t.Fail()
	}
	if (Range{From: a, Until: b}).Overlaps(Range{From: a, Until: a}) {
		t.Fail()
	}
	if (Range{From: a, Until: a}).Overlaps(Range{From: a, Until: b}) {
		t.Fail()
	}
}
