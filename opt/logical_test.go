package opt

import (
	"testing"
)

func TestString(t *testing.T) {
	s := expr(LogicalGet, "foo").String()
	if s != "(LogicalGet foo)" {
		t.Fatal(s)
	}
}
