package timer

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/georgewfraser/calvinist/globals"
)

// BatchSize is the length of each transaction processing batch in nanoseconds.
const BatchSize = 10 * 1000 * 1000 * time.Nanosecond

// TickSize is the minimum interval between transactions.
const TickSize = globals.P * time.Nanosecond

// RetainHistory is the length of time we preserve old records so that we can query previous states of the database.
const RetainHistory = 30 * 24 * time.Hour

var epoch = time.Unix(0, 0)

func floor(ns int64, slot int) int64 {
	rem := (ns - int64(slot)) % globals.P
	return ns - rem
}

func ceil(ns int64, slot int) int64 {
	return floor(ns+globals.P-1, slot)
}

func StartOfBatch(ns int64) int64 {
	rem := ns % globals.P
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
			next = prev + globals.P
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
