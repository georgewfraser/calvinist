package sequencer

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/transactions"
)

// Partition is a single sequencer that writes one partition of the transaction log
type Partition struct {
	transactions               kvs.Table
	partition, nextTransaction uint64
	recentBuffer               struct {
		since, until uint64
		transactions []Transaction
	}
}

// Connect to the backing key-value store
func Connect(store kvs.Table, partition uint64) *Partition {
	var s Partition
	s.transactions = kvsmock.Mem() // TODO
	s.partition = partition
	return &s
}

type key struct {
	Partition, Number uint64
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
func (s *Partition) Submit(serializedTransaction []byte) uint64 {
	key := encodeKey(key{Partition: s.partition, Number: s.nextTransaction})
	txn := encodeTransaction(Transaction{
		ReadVersion:  s.nextTransaction,
		WriteVersion: s.nextTransaction + 10,
		ReadSet:      transactions.ReadSet(serializedTransaction),
		WriteSet:     transactions.WriteSet(serializedTransaction),
		Serialized:   serializedTransaction,
	})
	s.transactions.Put(key, txn)
	s.nextTransaction++
	return s.nextTransaction - 1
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
	SinceTransaction, UntilTransaction uint64
	FromKey, UntilKey                  []byte
	Transactions                       []Transaction
}

func (s *Partition) fillRecentBuffer(sinceTransaction uint64) {
	if s.recentBuffer.until <= sinceTransaction {
		sinceKey := encodeKey(key{
			Partition: s.partition,
			Number:    sinceTransaction,
		})
		rows := s.transactions.Tail(sinceKey, s.nextTransaction)
		s.recentBuffer.transactions = make([]Transaction, len(rows))
		for i, row := range rows {
			txn := decodeTransaction(row.Value)
			s.recentBuffer.transactions[i] = txn
		}
		s.recentBuffer.since = sinceTransaction
		s.recentBuffer.until = s.nextTransaction
	}
}

// Recent retrieves a batch of recent transactions writing a key range.
func (s *Partition) Recent(sinceTransaction uint64, fromKey, untilKey []byte) Batch {
	s.fillRecentBuffer(sinceTransaction)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		writes := transactions.WriteSet(txn.Serialized)
		if transactions.ContainsRange(writes, fromKey, untilKey) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return Batch{
		SinceTransaction: sinceTransaction,
		UntilTransaction: s.nextTransaction,
		FromKey:          fromKey,
		UntilKey:         untilKey,
		Transactions:     filterTransactions,
	}
}
