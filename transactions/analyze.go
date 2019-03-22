package transactions

import (
	"bytes"
	"encoding/binary"
	"sync"

	"github.com/georgewfraser/hobbes/kvs"
)

// Range stores a range of keys.
type Range struct {
	Since, Until []byte
}

func (x Range) Overlaps(y Range) bool {
	return bytes.Compare(x.Since, y.Until) < 0 && bytes.Compare(y.Since, x.Until) < 0
}

func Overlaps(xs, ys []Range) bool {
	// TODO this can be sped up by sorting both sides
	for _, x := range xs {
		for _, y := range ys {
			if x.Overlaps(y) {
				return true
			}
		}
	}
	return false
}

type Exe = func(reads []kvs.Row) (writes []kvs.Row, aborted bool)
type MockTransaction struct {
	id            int
	reads, writes []Range
	execute       Exe
}

var knownTransactions = map[int]MockTransaction{}
var knownTransactionsLock sync.Mutex

func NewMock(reads, writes []Range, execute Exe) []byte {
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

func ReadSet(txn []byte) []Range {
	return Decode(txn).reads
}

func WriteSet(txn []byte) []Range {
	return Decode(txn).writes
}

func Execute(txn []byte, reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return Decode(txn).execute(reads)
}
