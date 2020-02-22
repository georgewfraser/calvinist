package tuple

import (
	"bytes"
	"math"
	"testing"
)

func TestWriteReadInt(t *testing.T) {
	examples := []int64{
		1,
		-1,
		0,
		math.MaxInt64,
		math.MinInt64,
	}
	for _, expect := range examples {
		found := readInt(bytes.NewReader(writeInt(expect)))
		if expect != found {
			t.Error(expect, found)
		}
	}
}

func TestIntBytes(t *testing.T) {
	examples := []struct {
		value  int64
		expect []byte
	}{
		{1, []byte{0b00000010}},
		{-1, []byte{0b00000001}},
		{math.MaxInt64, []byte{0b10000001, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b01111110}},
		{math.MinInt64, []byte{0b10000001, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b11111111, 0b01111111}},
	}
	for _, tt := range examples {
		found := writeInt(tt.value)
		if !bytes.Equal(tt.expect, found) {
			t.Errorf("%d\n\texpect:\t%08b\n\tfound:\t%08b", tt.value, tt.expect, found)
		}
	}
}
