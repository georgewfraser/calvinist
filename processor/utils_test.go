package processor

import "testing"

func TestOverlaps(t *testing.T) {
	a := []byte("a")
	b := []byte("b")
	c := []byte("c")
	if !overlaps([][]byte{a}, [][]byte{a}) {
		t.Fail()
	}
	if !overlaps([][]byte{a, b, c}, [][]byte{a}) {
		t.Fail()
	}
	if !overlaps([][]byte{a, b, c}, [][]byte{b}) {
		t.Fail()
	}
	if !overlaps([][]byte{a, b, c}, [][]byte{c}) {
		t.Fail()
	}
	if !overlaps([][]byte{a, b}, [][]byte{b, c}) {
		t.Fail()
	}
	if overlaps([][]byte{a, b}, [][]byte{c}) {
		t.Fail()
	}
	if overlaps([][]byte{a}, [][]byte{b, c}) {
		t.Fail()
	}
	if overlaps([][]byte{a}, [][]byte{}) {
		t.Fail()
	}
	if overlaps([][]byte{}, [][]byte{a}) {
		t.Fail()
	}
}
