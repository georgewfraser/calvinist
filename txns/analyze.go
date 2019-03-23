package txns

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
type MockTxn struct {
	id            int
	reads, writes []Range
	execute       Exe
}

var knownTxns = map[int]MockTxn{}
var knownTxnsLock sync.Mutex

func NewMock(reads, writes []Range, execute Exe) []byte {
	knownTxnsLock.Lock()
	defer knownTxnsLock.Unlock()

	txn := MockTxn{
		id:      len(knownTxns),
		reads:   reads,
		writes:  writes,
		execute: execute,
	}
	knownTxns[txn.id] = txn
	return Encode(txn)
}

func Encode(txn MockTxn) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(txn.id))
	return buf
}

func Decode(txn []byte) MockTxn {
	knownTxnsLock.Lock()
	defer knownTxnsLock.Unlock()

	id := int(binary.LittleEndian.Uint32(txn))
	if _, present := knownTxns[id]; !present {
		panic("transaction not registered")
	}
	return knownTxns[id]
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
