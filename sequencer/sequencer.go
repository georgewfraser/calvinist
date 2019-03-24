package sequencer

import (
	"bytes"
	"encoding/binary"
	"sync"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	sync.Mutex
	txns         kvs.Table
	slot         byte
	counter      *timer.Timer
	recentBuffer struct {
		since, until int64
		txns         []OrderedTxn
	}
}

// Connect to the backing key-value store
func Connect(store kvs.Table, slot byte, checkpoint int64) *Slot {
	return &Slot{
		txns:    mocks.Kvs(),
		slot:    slot,
		counter: timer.New(slot, checkpoint),
	}
}

// TODO rename OrderedTxn
// OrderedTxn is a single transaction that has been placed into the log
type OrderedTxn struct {
	txns.Txn
	Number int64
}

func encodeOrderedTxn(txn OrderedTxn) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.LittleEndian, txn.Number)
	binary.Write(buf, binary.LittleEndian, txn.Encode())
	return buf.Bytes()
}

func decodeOrderedTxn(serialized []byte) OrderedTxn {
	var txn OrderedTxn
	buf := bytes.NewReader(serialized)
	binary.Read(buf, binary.LittleEndian, &txn.Number)
	txn.Txn = txns.Decode(serialized[8:])
	return txn
}

// Submit a single transaction for addition to the log
func (s *Slot) Submit(txn txns.Txn) OrderedTxn {
	s.Lock()
	defer s.Unlock()

	number := s.counter.Tick()
	key := timer.Key(number)
	next := OrderedTxn{
		Number: number,
		Txn:    txn,
	}
	value := encodeOrderedTxn(next)
	s.txns.Put(key, value, number)
	return next
}

func rangeContainsAny(fromKey, untilKey []byte, writes []txns.Range) bool {
	part := txns.Range{Since: fromKey, Until: untilKey}
	for _, w := range writes {
		if part.Overlaps(w) {
			return true
		}
	}
	return false
}

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(sinceTxn, untilTxn int64, fromKey, untilKey []byte) []OrderedTxn {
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
		rows := s.txns.Scan(sinceKey, untilKey, untilTxn)
		s.recentBuffer.since = sinceTxn
		s.recentBuffer.until = untilTxn
		s.recentBuffer.txns = make([]OrderedTxn, len(rows))
		for i, row := range rows {
			txn := decodeOrderedTxn(row.Value)
			s.recentBuffer.txns[i] = txn
		}
	}

	// Select transactions in recentBuffer that match key range [fromKey, untilKey)
	filterTxns := []OrderedTxn{}
	for _, txn := range s.recentBuffer.txns {
		writes := txn.WriteSet()
		if rangeContainsAny(fromKey, untilKey, writes) {
			filterTxns = append(filterTxns, txn)
		}
	}

	return filterTxns
}
