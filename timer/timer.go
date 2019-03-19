package timer

import (
	"encoding/binary"
	"time"
)

// TODO eliminate ticks and use every ns

// TickSizeNs is the target amount of time between transactions in a single slot
const TickSizeNs = 100 * 1000

// MaxSlots is the maximum number of slots allowed in the transaction log
const MaxSlots = 256

// TransactionDurationNs is the amount of time we allow a transaction to execute before attempting to read its results.
// If this is too short, transactions will stall waiting for remote reads and we won't achieve TargetExecutionTimeNs.
const TransactionDurationNs = 10 * 1000 * 1000

// TargetExecutionTimeNs is the amount of time each transaction is expected to execute for, in nanoseconds.
// Execution does not include remote reads or conflict detection.
const TargetExecutionTimeNs = 100 * 1000

// MaxPendingTransactions is the maximum number of transactions that can be pending on a single partition.
const MaxPendingTransactions = TransactionDurationNs / TargetExecutionTimeNs

const RetainHistory = 7 * 24 * time.Hour

var epoch = time.Unix(0, 0)

func Now(slot byte) int64 {
	now := time.Now()
	ns := now.Sub(epoch) // Use the monotonic clock
	ticks := int64(ns) / TickSizeNs
	return ticks*MaxSlots + int64(slot)
}

type Timer struct {
	slot byte
	time int64
}

func New(slot byte, start int64) *Timer {
	ticks := start / MaxSlots
	time := ticks*MaxSlots + int64(slot)
	return &Timer{time: time}
}

func (t *Timer) Peek() int64 {
	return t.time
}

func (t *Timer) Tick() int64 {
	now := Now(t.slot)
	if t.time < now {
		t.time = now
	} else {
		ticks := t.time / MaxSlots
		ticks = ticks + 1
		t.time = ticks*MaxSlots + int64(t.slot)
	}
	return t.time
}

const maxTicks = 9223372036854775807 / MaxSlots

func Key(txn int64) []byte {
	ticks := uint64(txn) / MaxSlots
	slot := uint64(txn) % MaxSlots
	// Reverse order so consecutive transactions within a slot are next to each other,
	// different slots are far apart in the keyspace
	reverse := slot*maxTicks + ticks
	bs := make([]byte, 8)
	binary.BigEndian.PutUint64(bs, reverse)
	return bs
}

func Duration(since, until int64) time.Duration {
	ticks := (until - since) / MaxSlots
	ns := ticks * TickSizeNs
	return time.Duration(ns)
}

func Transactions(duration time.Duration) int64 {
	return int64(duration / TickSizeNs * MaxSlots)
}
