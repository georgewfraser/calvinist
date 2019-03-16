package sequencer

import (
	"bytes"
	"encoding/gob"
	"sync"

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
func Connect(store kvs.Table, slot byte) *Slot {
	return &Slot{
		transactions: kvsmock.Mem(),
		slot:         slot,
		counter:      timer.New(slot, timer.Now(slot)), // TODO recover from checkpoint
	}
}

// Transaction is a single transaction that has been placed into the log
type Transaction struct {
	ReadVersion, WriteVersion int64
	Serialized                []byte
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

	reads := s.counter.Tick()
	writes := reads + timer.MaxTransactionDurationNs/timer.MaxSlots
	key := timer.Key(reads)
	txn := Transaction{
		ReadVersion:  reads,
		WriteVersion: writes,
		Serialized:   serializedTransaction,
	}
	value := encodeTransaction(txn)
	s.transactions.Put(key, value, reads)
	return txn
}

func (s *Slot) fillRecentBuffer(sinceTxn, untilTxn int64) {
	if s.recentBuffer.since != sinceTxn || s.recentBuffer.until != untilTxn {
		s.counter.Wait(untilTxn) // TODO this decision could get reversed by recovery
		sinceKey := timer.Key(sinceTxn)
		untilKey := timer.Key(untilTxn)
		rows := s.transactions.Range(sinceKey, untilKey, untilTxn)
		s.recentBuffer.since = sinceTxn
		s.recentBuffer.until = untilTxn
		s.recentBuffer.transactions = make([]Transaction, len(rows))
		for i, row := range rows {
			txn := decodeTransaction(row.Value)
			s.recentBuffer.transactions[i] = txn
		}
	}
}

func rangeContainsAny(fromKey, untilKey []byte, writes [][]byte) bool {
	for _, key := range writes {
		if bytes.Compare(fromKey, key) <= 0 && bytes.Compare(key, untilKey) < 0 {
			return true
		}
	}
	return false
}

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(sinceTxn, untilTxn int64, fromKey, untilKey []byte) []Transaction {
	s.Lock()
	defer s.Unlock()

	s.fillRecentBuffer(sinceTxn, untilTxn)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		writes := transactions.WriteSet(txn.Serialized)
		if rangeContainsAny(fromKey, untilKey, writes) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return filterTransactions
}
