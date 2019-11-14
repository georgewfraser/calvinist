package timer

import (
	"fmt"
	"sync/atomic"
	"time"
)

// MaxSlots is the maximum number of slots allowed in the transaction log.
const MaxSlots = 100

// TxnDurationNs is the amount of time we allow a transaction to execute before attempting to read its results.
// If this is too short, transactions will stall waiting for remote reads and we won't achieve TargetExecutionTimeNs.
const TxnDurationNs = 10 * 1000 * 1000

// TargetExecutionTimeNs is the amount of time each transaction is expected to execute for, in nanoseconds.
// Execution does not include remote reads or conflict detection.
const TargetExecutionTimeNs = 100 * 1000

// PendingTxns is the number of transactions such that the oldest transaction is TxnDurationNs older than the youngest transaction,
// assuming each transaction takes TargetExecutionTimeNs to execute.
const PendingTxns = TxnDurationNs / TargetExecutionTimeNs

// BatchSizeNs is the length of each transaction processing batch in nanoseconds.
const BatchSizeNs = 10 * 1000 * 1000

const BatchSizePerSlot = BatchSizeNs / MaxSlots

// RetainHistory is the length of time we preserve old records so that we can query previous states of the database.
const RetainHistory = 30 * 24 * time.Hour

var epoch = time.Unix(0, 0)

func Floor(ns int64, slot int) int64 {
	rem := (ns - int64(slot)) % MaxSlots
	return ns - rem
}

func Ceil(ns int64, slot int) int64 {
	return Floor(ns+MaxSlots-1, slot)
}

func StartOfBatch(ns int64) int64 {
	rem := ns % MaxSlots
	return ns - rem
}

func EndOfBatch(ns int64) int64 {
	return StartOfBatch(ns) + BatchSizeNs
}

func nanoSinceEpoch() int64 {
	return time.Now().Sub(epoch).Nanoseconds() // Use the monotonic clock
}

func Now(slot int) int64 {
	ns := nanoSinceEpoch()
	return Floor(ns, slot)
}

type Timer struct {
	slot int
	time int64
}

func New(slot int) *Timer {
	return &Timer{slot: slot, time: Now(slot)}
}

func (t *Timer) Peek() int64 {
	return t.time
}

func (t *Timer) Tick() int64 {
	attempts := 0
	for {
		prev := t.time
		next := Now(t.slot)
		if next <= prev {
			next = prev + MaxSlots
		}
		if atomic.CompareAndSwapInt64(&t.time, prev, next) {
			return next
		}
		attempts++
	}
}

func (t *Timer) Wait(until int64) {
	for t.Tick() < until {
		future := time.Unix(0, until)
		wait := time.Until(future)
		if wait > BatchSizeNs*time.Nanosecond {
			panic(fmt.Sprint(wait, " is too long to wait"))
		}
		time.Sleep(wait)
	}
}
