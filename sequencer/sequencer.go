package sequencer

import (
	"bytes"
	"encoding/gob"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/transactions"
)

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	transactions kvs.Table
	slot         byte
	now          uint64
	recentBuffer struct {
		since, until uint64
		transactions []Transaction
	}
}

func (s *Slot) global() uint64 {
	return transactions.Global(s.slot, s.now)
}

func (s *Slot) tick() uint64 {
	now := uint64(time.Now().UnixNano()) / transactions.TickSizeNs
	if s.now < now {
		s.now = now
	} else {
		s.now++
	}
	return s.global()
}

func (s *Slot) wait(global uint64) {
	for s.global() < global {
		// TODO this decision could get reversed by recovery,
		// need to write a no-op transaction to the log to ensure tick never goes backwards
		now := s.tick()
		ns := transactions.Duration(now, global)
		time.Sleep(ns)
	}
}

// Connect to the backing key-value store
func Connect(store kvs.Table, slot byte) *Slot {
	var s Slot
	s.transactions = kvsmock.Mem() // TODO
	s.slot = slot
	return &s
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
func (s *Slot) Submit(serializedTransaction []byte) uint64 {
	global := s.tick()
	key := transactions.Key(global)
	txn := encodeTransaction(Transaction{
		ReadVersion:  global,
		WriteVersion: global + 10,
		ReadSet:      transactions.ReadSet(serializedTransaction),
		WriteSet:     transactions.WriteSet(serializedTransaction),
		Serialized:   serializedTransaction,
	})
	s.transactions.Put(key, txn, global)
	return global
}

// Transaction is a single transaction that has been placed into the log
type Transaction struct {
	ReadVersion, WriteVersion uint64
	ReadSet, WriteSet         [][]byte
	Serialized                []byte
}

func (s *Slot) fillRecentBuffer(sinceTxn, untilTxn uint64) {
	if s.recentBuffer.since != sinceTxn || s.recentBuffer.until != untilTxn {
		s.wait(untilTxn)
		sinceKey := transactions.Key(sinceTxn)
		untilKey := transactions.Key(untilTxn)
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

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(sinceTxn, untilTxn uint64, fromKey, untilKey []byte) []Transaction {
	s.fillRecentBuffer(sinceTxn, untilTxn)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		writes := transactions.WriteSet(txn.Serialized)
		if transactions.ContainsRange(writes, fromKey, untilKey) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return filterTransactions
}
