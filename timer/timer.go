package timer

import (
	"fmt"
	"sync/atomic"
	"time"
)

// MaxSlots is the maximum number of slots allowed in the transaction log.
const MaxSlots = 100

// TxnDuration is the amount of time we allow a transaction to execute before attempting to read its results.
// If this is too short, transactions will stall waiting for remote reads and we won't achieve TargetExecutionTime.
const TxnDuration = 10 * 1000 * 1000 * time.Nanosecond

// TargetExecutionTime is the amount of time each transaction is expected to execute for, in nanoseconds.
// Execution does not include remote reads or conflict detection.
const TargetExecutionTime = 100 * 1000 * time.Nanosecond

// PendingTxns is the number of transactions such that the oldest transaction is TxnDuration older than the youngest transaction,
// assuming each transaction takes TargetExecutionTime to execute.
const PendingTxns = int(TxnDuration / TargetExecutionTime)

// BatchSize is the length of each transaction processing batch in nanoseconds.
const BatchSize = 10 * 1000 * 1000 * time.Nanosecond

// TickSize is the minimum interval between transactions.
const TickSize = MaxSlots * time.Nanosecond

// RetainHistory is the length of time we preserve old records so that we can query previous states of the database.
const RetainHistory = 30 * 24 * time.Hour

var epoch = time.Unix(0, 0)

func floor(ns int64, slot int) int64 {
	rem := (ns - int64(slot)) % MaxSlots
	return ns - rem
}

func ceil(ns int64, slot int) int64 {
	return floor(ns+MaxSlots-1, slot)
}

func StartOfBatch(ns int64) int64 {
	rem := ns % MaxSlots
	return ns - rem
}

func EndOfBatch(ns int64) int64 {
	return StartOfBatch(ns) + BatchSize.Nanoseconds()
}

func Now() int64 {
	return time.Now().Sub(epoch).Nanoseconds() // Use the monotonic clock
}

func NextTxn(slot int) int64 {
	return ceil(Now(), slot)
}

type Timer struct {
	slot int
	time int64
}

func New(slot int) *Timer {
	return &Timer{slot: slot, time: NextTxn(slot)}
}

func (t *Timer) Peek() int64 {
	return t.time
}

func (t *Timer) Tick() int64 {
	attempts := 0
	for {
		prev := t.time
		next := NextTxn(t.slot)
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
		if wait > BatchSize*time.Nanosecond {
			panic(fmt.Sprint(wait, " is too long to wait"))
		}
		time.Sleep(wait)
	}
}
