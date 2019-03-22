package sequencer

import (
	"bytes"
	"encoding/gob"
	"sync"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	sync.Mutex
	transactions kvs.Table
	slot         byte
	counter      *timer.Timer
	recentBuffer struct {
		since, until int64
		transactions []Transaction
	}
}

// Connect to the backing key-value store
func Connect(store kvs.Table, slot byte, checkpoint int64) *Slot {
	return &Slot{
		transactions: kvsmock.Mem(),
		slot:         slot,
		counter:      timer.New(slot, checkpoint),
	}
}

// Transaction is a single transaction that has been placed into the log
type Transaction struct {
	Number        int64
	Reads, Writes []transactions.Range
	Serialized    []byte
}

func encodeTransaction(txn Transaction) []byte {
	buffer := bytes.Buffer{}
	encode := gob.NewEncoder(&buffer)
	err := encode.Encode(&txn)
	if err != nil {
		panic(err)
	}
	return buffer.Bytes()
}

func decodeTransaction(serialized []byte) Transaction {
	var txn Transaction
	decode := gob.NewDecoder(bytes.NewReader(serialized))
	err := decode.Decode(&txn)
	if err != nil {
		panic(err)
	}
	return txn
}

// Submit a single transaction for addition to the log
func (s *Slot) Submit(serializedTransaction []byte) Transaction {
	s.Lock()
	defer s.Unlock()

	number := s.counter.Tick()
	key := timer.Key(number)
	txn := Transaction{
		Number:     number,
		Reads:      transactions.ReadSet(serializedTransaction),
		Writes:     transactions.WriteSet(serializedTransaction),
		Serialized: serializedTransaction,
	}
	value := encodeTransaction(txn)
	s.transactions.Put(key, value, number)
	return txn
}

func rangeContainsAny(fromKey, untilKey []byte, writes []transactions.Range) bool {
	part := transactions.Range{Since: fromKey, Until: untilKey}
	for _, w := range writes {
		if part.Overlaps(w) {
			return true
		}
	}
	return false
}

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(sinceTxn, untilTxn int64, fromKey, untilKey []byte) []Transaction {
	// Wait for untilTxn to pass.
	// Once untilTxn has passed, it's impossible for a new transaction to enter the time window [sinceTxn, untilTxn).
	for timer.Now(s.slot) < untilTxn {
		wait := time.Duration(untilTxn - timer.Now(s.slot))
		println("sleep", wait)
		time.Sleep(wait)
	}

	// Ensure that recentBuffer matches [sinceTxn, untilTxn)
	s.Lock()
	defer s.Unlock()
	if s.recentBuffer.since != sinceTxn || s.recentBuffer.until != untilTxn {
		sinceTxn := timer.Round(sinceTxn, s.slot)
		untilTxn := timer.Round(untilTxn, s.slot)
		sinceKey := timer.Key(sinceTxn)
		untilKey := timer.Key(untilTxn)
		rows := s.transactions.Scan(sinceKey, untilKey, untilTxn)
		s.recentBuffer.since = sinceTxn
		s.recentBuffer.until = untilTxn
		s.recentBuffer.transactions = make([]Transaction, len(rows))
		for i, row := range rows {
			txn := decodeTransaction(row.Value)
			s.recentBuffer.transactions[i] = txn
		}
	}

	// Select transactions in recentBuffer that match key range [fromKey, untilKey)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		writes := transactions.WriteSet(txn.Serialized)
		if rangeContainsAny(fromKey, untilKey, writes) {
			filterTransactions = append(filterTransactions, txn)
		}
	}

	return filterTransactions
}
