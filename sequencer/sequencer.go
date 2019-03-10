package sequencer

import (
	"bytes"
	"encoding/binary"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/transactions"
)

// Partition is a single sequencer that writes one partition of the transaction log
type Partition struct {
	transactions       kvs.Table
	partition, counter uint64
	recentBuffer       struct {
		since, until uint64
		transactions []Transaction
	}
}

// Connect to the backing key-value store
func Connect(backingStore kvs.Store, partition uint64) *Partition {
	var s Partition
	s.transactions = backingStore.Table("System", "Transactions")
	s.partition = partition
	return &s
}

type key struct {
	Partition, Number uint64
}

func (s *Partition) encodeKey(number uint64) []byte {
	key := key{s.partition, number}
	buffer := bytes.Buffer{}
	err := binary.Write(&buffer, binary.LittleEndian, key)
	if err != nil {
		panic(err)
	}
	return buffer.Bytes()
}

func (s *Partition) decodeKey(serialized []byte) key {
	var key key
	err := binary.Read(bytes.NewReader(serialized), binary.LittleEndian, &key)
	if err != nil {
		panic(err)
	}
	return key
}

// Submit a single transaction for addition to the log
func (s *Partition) Submit(txn []byte) uint64 {
	s.transactions.Put(s.encodeKey(s.counter), txn)
	s.counter++
	return s.counter - 1
}

// Transaction is a single transaction that has been placed into the log
type Transaction struct {
	Number     uint64
	Serialized []byte
}

// Batch contains all transactions in [Since, Until),
// that include [FromKey, UntilKey) in their read or write set.
type Batch struct {
	Since, Until      uint64
	FromKey, UntilKey []byte
	Transactions      []Transaction
}

func (s *Partition) fillRecentBuffer(sinceTransaction uint64) {
	if s.recentBuffer.until <= sinceTransaction {
		rows := s.transactions.Tail(s.encodeKey(sinceTransaction), s.counter)
		s.recentBuffer.transactions = make([]Transaction, len(rows))
		for i, txn := range rows {
			key := s.decodeKey(txn.Key)
			s.recentBuffer.transactions[i] = Transaction{key.Number, txn.Value}
		}
		s.recentBuffer.since = sinceTransaction
		s.recentBuffer.until = s.counter
	}
}

// Recent retrieves a batch of recent transactions reading or writing a key range.
func (s *Partition) Recent(sinceTransaction uint64, fromKey, untilKey []byte) Batch {
	s.fillRecentBuffer(sinceTransaction)
	filterTransactions := []Transaction{}
	for _, txn := range s.recentBuffer.transactions {
		reads := transactions.ReadSet(txn.Serialized)
		if reads.ContainsRange(fromKey, untilKey) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return Batch{
		Since:        sinceTransaction,
		Until:        s.counter,
		FromKey:      fromKey,
		UntilKey:     untilKey,
		Transactions: filterTransactions,
	}
}
