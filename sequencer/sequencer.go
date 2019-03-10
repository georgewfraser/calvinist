package sequencer

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/transactions"
)

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	transactions kvs.Table
	slot         uint16
	tick         uint64
	recentBuffer struct {
		since, until uint64
		transactions []Transaction
	}
}

func (s *Slot) Tick() uint64 {
	now := uint64(time.Now().UnixNano())
	if s.tick < now {
		s.tick = now
	} else {
		s.tick++
	}
	return s.tick
}

// Connect to the backing key-value store
func Connect(store kvs.Table, slot uint16) *Slot {
	var s Slot
	s.transactions = kvsmock.Mem() // TODO
	s.slot = slot
	return &s
}

type key struct {
	Slot   uint16
	Number uint64
}

func encodeKey(key key) []byte {
	buffer := bytes.Buffer{}
	err := binary.Write(&buffer, binary.LittleEndian, key)
	if err != nil {
		panic(err)
	}
	return buffer.Bytes()
}

func decodeKey(serialized []byte) key {
	var key key
	err := binary.Read(bytes.NewReader(serialized), binary.LittleEndian, &key)
	if err != nil {
		panic(err)
	}
	return key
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
	next := s.Tick()
	key := encodeKey(key{Slot: s.slot, Number: next})
	txn := encodeTransaction(Transaction{
		ReadVersion:  next,
		WriteVersion: next + 10,
		ReadSet:      transactions.ReadSet(serializedTransaction),
		WriteSet:     transactions.WriteSet(serializedTransaction),
		Serialized:   serializedTransaction,
	})
	s.transactions.Put(key, txn)
	next++
	return next - 1
}

// Transaction is a single transaction that has been placed into the log
type Transaction struct {
	ReadVersion, WriteVersion uint64
	ReadSet, WriteSet         [][]byte
	Serialized                []byte
}

// Batch contains all transactions in [Since, Until),
// that include [FromKey, UntilKey) in their read or write set.
type Batch struct {
	SinceTxn, UntilTxn uint64
	FromKey, UntilKey  []byte
	Transactions       []Transaction
}

func (s *Slot) fillRecentBuffer(sinceTxn uint64) {
	if s.recentBuffer.until <= sinceTxn {
		sinceKey := encodeKey(key{
			Slot:   s.slot,
			Number: sinceTxn,
		})
		rows := s.transactions.Tail(sinceKey, s.tick)
		s.recentBuffer.transactions = make([]Transaction, len(rows))
		for i, row := range rows {
			txn := decodeTransaction(row.Value)
			s.recentBuffer.transactions[i] = txn
		}
		s.recentBuffer.since = sinceTxn
		s.recentBuffer.until = s.tick
	}
}

// Recent retrieves a batch of recent transactions writing a key range.
func (s *Slot) Recent(sinceTxn uint64, fromKey, untilKey []byte) Batch {
	s.fillRecentBuffer(sinceTxn)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		writes := transactions.WriteSet(txn.Serialized)
		if transactions.ContainsRange(writes, fromKey, untilKey) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return Batch{
		SinceTxn:     sinceTxn,
		UntilTxn:     s.tick,
		FromKey:      fromKey,
		UntilKey:     untilKey,
		Transactions: filterTransactions,
	}
}
