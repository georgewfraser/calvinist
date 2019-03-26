package txns

import "testing"

func TestOverlaps(t *testing.T) {
	a := Simple("a")
	b := Simple("b")
	c := Simple("c")
	d := Simple("d")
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
