package transactions

import (
	"encoding/binary"
	"sync"

	"github.com/georgewfraser/hobbes/kvs"
)

type Exe = func(reads []kvs.Row) (writes []kvs.Row, aborted bool)
type MockTransaction struct {
	id            int
	reads, writes [][]byte
	execute       Exe
}

var knownTransactions = map[int]MockTransaction{}
var knownTransactionsLock sync.Mutex

func NewMock(reads, writes [][]byte, execute Exe) []byte {
	knownTransactionsLock.Lock()
	defer knownTransactionsLock.Unlock()

	txn := MockTransaction{
		id:      len(knownTransactions),
		reads:   reads,
		writes:  writes,
		execute: execute,
	}
	knownTransactions[txn.id] = txn
	return Encode(txn)
}

func Encode(txn MockTransaction) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(txn.id))
	return buf
}

func Decode(txn []byte) MockTransaction {
	knownTransactionsLock.Lock()
	defer knownTransactionsLock.Unlock()

	id := int(binary.LittleEndian.Uint32(txn))
	if _, present := knownTransactions[id]; !present {
		panic("transaction not registered")
	}
	return knownTransactions[id]
}

func ReadSet(txn []byte) [][]byte {
	return Decode(txn).reads
}

func WriteSet(txn []byte) [][]byte {
	return Decode(txn).writes
}

func Execute(txn []byte, reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return Decode(txn).execute(reads)
}
