package transactions

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestCompareSlots(t *testing.T) {
	if Global(1, 1) >= Global(2, 1) {
		t.Error("(1, 1) is not < (2, 1)")
	}
}
func TestCompareNumbers(t *testing.T) {
	if Global(1, 1) >= Global(1, 2) {
		t.Error("(1, 1) is not < (1, 2)")
	}
}
func TestNumberWins(t *testing.T) {
	if Global(2, 1) >= Global(1, 2) {
		t.Error("(2, 1) is not < (1, 2)")
	}
}
func TestDuration(t *testing.T) {
	since := Global(1, 1)
	until := Global(10, 2)
	ns := Duration(since, until)
	if ns != 100 {
		t.Error("(1, 100) until (10, 200) was", ns)
	}
}
func TestTick(t *testing.T) {
	now := uint64(time.Now().UnixNano() / 100)
	later := now + 1
	nowBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(nowBytes, now)
	laterBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(laterBytes, later)
	nowGlobal := Global(0, now)
	laterGlobal := Global(0, later)
	nowGlobalBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(nowGlobalBytes, nowGlobal)
	laterGlobalBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(laterGlobalBytes, laterGlobal)
	if nowGlobal >= laterGlobal {
		t.Error(nowGlobalBytes, "is after", laterGlobalBytes)
	}
}
