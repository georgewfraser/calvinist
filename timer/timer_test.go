package timer

import (
	"sync"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/globals"
)

func x(slot int, ticks int64) int64 {
	ns := ticks*globals.P + int64(slot)
	return floor(ns, slot)
}

func TestDistinctKeys(t *testing.T) {
	distincts := map[int64]bool{}
	for key := int64(0); key < 100*1000; key++ {
		if distincts[key] {
			t.Error(key, "is already present")
		}
		distincts[key] = true
	}
}

func TestNowIsMonotonic(t *testing.T) {
	for slot := 0; slot < 3; slot++ {
		last := NextTxn(slot)
		for i := 0; i < 100; i++ {
			now := NextTxn(slot)
			if now < last {
				t.Error("now", now, "<", last)
			}
			last = now
			time.Sleep(100 * 1000)
		}
	}
}

func TestTick100(t *testing.T) {
	count := New(0)
	last := count.Tick()
	for i := 0; i < 100; i++ {
		peek := count.Peek()
		if peek != last {
			t.Error("peek", peek, "<>", last)
		}
		next := count.Tick()
		if next <= last {
			t.Error("tick", next, "<=", last)
		}
		last = next
	}
}

func TestCompareSlots(t *testing.T) {
	if x(1, 1) >= x(2, 1) {
		t.Error("(1, 1) is not < (2, 1)")
	}
}
func TestCompareNumbers(t *testing.T) {
	if x(1, 1) >= x(1, 2) {
		t.Error("(1, 1) is not < (1, 2)")
	}
}
func TestNumberWins(t *testing.T) {
	if x(2, 1) >= x(1, 2) {
		t.Error("(2, 1) is not < (1, 2)")
	}
}
func TestDuration(t *testing.T) {
	since := x(1, 1)
	until := x(10, 2)
	ns := until - since
	if ns != globals.P+10-1 {
		t.Error("(1, 100) until (10, 200) was", ns)
	}
}

func TestConcurrency(t *testing.T) {
	uniques := make(map[int64]bool)
	var latch sync.Mutex
	timer := New(0)
	increment100Times := func() {
		for i := 0; i < 100; i++ {
			next := timer.Tick()
			latch.Lock()
			uniques[next] = true
			latch.Unlock()
		}
	}
	for i := 0; i < 100; i++ {
		go increment100Times()
	}
	time.Sleep(time.Second)
	if len(uniques) != 100*100 {
		t.Error(len(uniques))
	}
}
