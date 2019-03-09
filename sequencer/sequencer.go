package sequencer

import (
	"bytes"
	"encoding/binary"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/transactions"
)

var config struct {
	checkpoints, transactions kvs.Table
	partition, counter        uint64
}

// Connect to the backing key-value store
func Connect(backingStore kvs.Store, partition uint64) {
	config.transactions = backingStore.Table("System", "Transactions")
	config.checkpoints = backingStore.Table("System", "Checkpoints")
	config.partition = partition
}

type key struct {
	Partition, Number uint64
}

var keyBuffer bytes.Buffer

func encodeKey(number uint64) []byte {
	key := key{config.partition, number}
	keyBuffer.Reset()
	err := binary.Write(&keyBuffer, binary.LittleEndian, key)
	if err != nil {
		panic(err)
	}
	return keyBuffer.Bytes()
}

func decodeKey(bytes []byte) key {
	var key key
	keyBuffer.Reset()
	keyBuffer.Write(bytes)
	err := binary.Read(&keyBuffer, binary.LittleEndian, &key)
	if err != nil {
		panic(err)
	}
	return key
}

// Submit a single transaction for addition to the log
func Submit(txn []byte) uint64 {
	config.transactions.Put(encodeKey(config.counter), txn)
	config.counter++
	return config.counter - 1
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

var recentBuffer struct {
	since, until uint64
	transactions []Transaction
}

func fillRecentBuffer(sinceTransaction uint64) {
	if recentBuffer.until <= sinceTransaction {
		rows := config.transactions.Tail(encodeKey(sinceTransaction))
		recentBuffer.transactions = make([]Transaction, len(rows))
		for i, txn := range rows {
			key := decodeKey(txn.Key)
			recentBuffer.transactions[i] = Transaction{key.Number, txn.Value}
		}
		recentBuffer.since = sinceTransaction
		recentBuffer.until = config.counter
	}
}

// Recent retrieves a batch of recent transactions reading or writing a key range.
func Recent(sinceTransaction uint64, fromKey, untilKey []byte) Batch {
	fillRecentBuffer(sinceTransaction)
	filterTransactions := []Transaction{}
	for _, txn := range recentBuffer.transactions {
		reads := transactions.ReadSet(txn.Serialized)
		if reads.ContainsRange(fromKey, untilKey) {
			filterTransactions = append(filterTransactions, txn)
		}
	}
	return Batch{
		Since:        sinceTransaction,
		Until:        config.counter,
		FromKey:      fromKey,
		UntilKey:     untilKey,
		Transactions: filterTransactions,
	}
}
