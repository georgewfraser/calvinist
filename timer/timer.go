package timer

import (
	"encoding/binary"
	"math"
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

// RetainHistory is the length of time we preserve old records so that we can query previous states of the database.
const RetainHistory = 30 * 24 * time.Hour

var epoch = time.Unix(0, 0)

func Floor(ns int64, slot byte) int64 {
	rem := (ns - int64(slot)) % MaxSlots
	return ns - rem
}

func Ceil(ns int64, slot byte) int64 {
	return Floor(ns+MaxSlots-1, slot)
}

func Now(slot byte) int64 {
	now := time.Now()
	ns := now.Sub(epoch).Nanoseconds() // Use the monotonic clock
	return Floor(ns, slot)
}

type Timer struct {
	slot byte
	time int64
}

func New(slot byte, ns int64) *Timer {
	ns = Floor(ns, slot)
	return &Timer{slot: slot, time: ns}
}

func (t *Timer) Peek() int64 {
	return t.time
}

func (t *Timer) Tick() int64 {
	now := Now(t.slot)
	if t.time < now {
		t.time = now
	} else {
		t.time = t.time + MaxSlots
	}
	return t.time
}

const maxTicks = math.MaxInt64 / MaxSlots

func Key(txn int64) []byte {
	ticks := txn / MaxSlots
	slot := txn % MaxSlots
	// Reverse order so consecutive transactions within a slot are next to each other,
	// different slots are far apart in the keyspace.
	reverse := slot*maxTicks + ticks
	slice := make([]byte, 8)
	binary.LittleEndian.PutUint64(slice, uint64(reverse))
	return slice
}

func Txn(key []byte) int64 {
	txn := int64(binary.LittleEndian.Uint64(key))
	slot := txn / maxTicks
	ticks := txn % maxTicks
	return ticks*MaxSlots + slot
}
