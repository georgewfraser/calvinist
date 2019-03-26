package timer

import (
	"testing"
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/txns"
)

func txn(slot byte, ticks int64) int64 {
	return New(slot, ticks*MaxSlots+int64(slot)).time
}

func TestDistinctKeys(t *testing.T) {
	distincts := map[int64]bool{}
	for i := int64(0); i < 100*1000; i++ {
		key := int64(Key(i).(lua.Int))
		if distincts[key] {
			t.Error(key, "is already present")
		}
		distincts[key] = true
	}
}

func TestKeyOrder(t *testing.T) {
	for slot := byte(0); slot < 3; slot++ {
		now := Now(slot)
		before := Key(txn(slot, now))
		after := Key(txn(slot, now+1))
		if !txns.Less(before, after) {
			t.Fail()
		}
	}
}

func TestNowIsMonotonic(t *testing.T) {
	for slot := byte(0); slot < 3; slot++ {
		last := Now(slot)
		for i := 0; i < 100; i++ {
			now := Now(slot)
			if now < last {
				t.Error("now", now, "<", last)
			}
			last = now
			time.Sleep(100 * 1000)
		}
	}
}

func TestTick100(t *testing.T) {
	count := New(0, 0)
	last := count.Tick()
	for i := 0; i < 100; i++ {
		t.Log("last", last)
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
	if txn(1, 1) >= txn(2, 1) {
		t.Error("(1, 1) is not < (2, 1)")
	}
}
func TestCompareNumbers(t *testing.T) {
	if txn(1, 1) >= txn(1, 2) {
		t.Error("(1, 1) is not < (1, 2)")
	}
}
func TestNumberWins(t *testing.T) {
	if txn(2, 1) >= txn(1, 2) {
		t.Error("(2, 1) is not < (1, 2)")
	}
}
func TestDuration(t *testing.T) {
	since := txn(1, 1)
	until := txn(10, 2)
	ns := until - since
	if ns != MaxSlots+10-1 {
		t.Error("(1, 100) until (10, 200) was", ns)
	}
}
