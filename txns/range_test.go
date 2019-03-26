package txns

import (
	"testing"

	"github.com/Azure/golua/lua"
)

func TestOverlaps(t *testing.T) {
	a := lua.String("a")
	b := lua.String("b")
	c := lua.String("c")
	d := lua.String("d")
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
