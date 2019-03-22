package transactions

import "testing"

func TestOverlaps(t *testing.T) {
	a := []byte("a")
	b := []byte("b")
	c := []byte("c")
	d := []byte("d")
	if !(Range{Since: a, Until: b}).Overlaps(Range{Since: a, Until: b}) {
		t.Fail()
	}
	if !(Range{Since: a, Until: d}).Overlaps(Range{Since: a, Until: b}) {
		t.Fail()
	}
	if !(Range{Since: a, Until: d}).Overlaps(Range{Since: b, Until: c}) {
		t.Fail()
	}
	if !(Range{Since: a, Until: d}).Overlaps(Range{Since: c, Until: d}) {
		t.Fail()
	}
	if !(Range{Since: a, Until: c}).Overlaps(Range{Since: b, Until: d}) {
		t.Fail()
	}
	if (Range{Since: a, Until: c}).Overlaps(Range{Since: c, Until: d}) {
		t.Fail()
	}
	if (Range{Since: a, Until: b}).Overlaps(Range{Since: b, Until: d}) {
		t.Fail()
	}
	if (Range{Since: a, Until: b}).Overlaps(Range{Since: a, Until: a}) {
		t.Fail()
	}
	if (Range{Since: a, Until: a}).Overlaps(Range{Since: a, Until: b}) {
		t.Fail()
	}
}
