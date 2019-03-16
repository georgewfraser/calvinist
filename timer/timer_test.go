package timer

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"
)

func txn(slot byte, ticks int64) int64 {
	return New(slot, ticks*MaxSlots+int64(slot)).Peek()
}

func TestDistinctKeys(t *testing.T) {
	distincts := map[string]bool{}
	for i := int64(0); i < 100*1000; i++ {
		key := base64.StdEncoding.EncodeToString(Key(i))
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
		if bytes.Compare(before, after) >= 0 {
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
			time.Sleep(TickSizeNs)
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
	ns := Duration(since, until)
	if ns != TickSizeNs {
		t.Error("(1, 100) until (10, 200) was", ns)
	}
}
