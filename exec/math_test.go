package exec

import (
	"math"
	"testing"
)

func TestLog(t *testing.T) {
	x := float64(2)
	y := math.Inf(1)
	log := logb(x, y)
	if !math.IsNaN(log) {
		t.Error(log)
	}
}
