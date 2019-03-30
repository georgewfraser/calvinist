package sequencer

import (
	"sync"
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	sync.Mutex
	txns         kvs.Store
	slot         byte
	counter      *timer.Timer
	recentBuffer struct {
		since, until int64
		txns         []Txn
	}
}

// Connect to the backing key-value store
func Connect(store kvs.Store, slot byte, checkpoint int64) *Slot {
	return &Slot{
		txns:    mocks.Kvs(),
		slot:    slot,
		counter: timer.New(slot, checkpoint),
	}
}

// Txn is a single transaction that has been placed into the log
type Txn struct {
	Source string
	Number int64
}

func decodeOrderedTxn(key, value lua.Value) Txn {
	return Txn{
		Source: string(value.(lua.String)),
		Number: timer.Txn(key),
	}
}

// Submit a single transaction for addition to the log
func (s *Slot) Submit(txn string) int64 {
	s.Lock()
	defer s.Unlock()

	number := s.counter.Tick()
	key := timer.Key(number)
	s.txns.Put("Transactions", key, lua.String(txn), number)
	return number
}

func rangeContainsAny(fromKey, untilKey lua.Value, writes []txns.Range) bool {
	for _, w := range writes {
		if txns.Less(fromKey, w.Until) && txns.Less(w.Since, untilKey) {
			return true
		}
	}
	return false
}

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(sinceTxn, untilTxn int64, fromKey, untilKey lua.Value) []Txn {
	// Wait for untilTxn to pass.
	// Once untilTxn has passed, it's impossible for a new transaction to enter the time window [sinceTxn, untilTxn).
	for timer.Now(s.slot) < untilTxn {
		wait := time.Duration(untilTxn - timer.Now(s.slot))
		time.Sleep(wait)
	}

	// Ensure that recentBuffer matches [sinceTxn, untilTxn)
	s.Lock()
	defer s.Unlock()
	if s.recentBuffer.since != sinceTxn || s.recentBuffer.until != untilTxn {
		sinceTxn := timer.Floor(sinceTxn, s.slot)
		untilTxn := timer.Ceil(untilTxn, s.slot)
		sinceKey := timer.Key(sinceTxn)
		untilKey := timer.Key(untilTxn)
		rows := s.txns.Range("Transactions", sinceKey, untilKey, untilTxn)
		s.recentBuffer.since = sinceTxn
		s.recentBuffer.until = untilTxn
		s.recentBuffer.txns = make([]Txn, len(rows))
		for i, row := range rows {
			txn := decodeOrderedTxn(row.Key, row.Value)
			s.recentBuffer.txns[i] = txn
		}
	}

	// Select transactions in recentBuffer that match key range [fromKey, untilKey)
	filterTxns := []Txn{}
	for _, txn := range s.recentBuffer.txns {
		writes := txns.Writes(txn.Source)
		if rangeContainsAny(fromKey, untilKey, writes) {
			filterTxns = append(filterTxns, txn)
		}
	}

	return filterTxns
}
