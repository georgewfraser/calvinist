package txns

import (
	"encoding/binary"
	"sync"

	"github.com/georgewfraser/hobbes/kvs"
)

type Exe = func(reads []kvs.Row) (writes []kvs.Row, aborted bool)

// Txn is a transaction that can analyzed and executed deterministically.
type Txn struct {
	id            int
	reads, writes []Range
	execute       Exe
}

var knownTxns = map[int]Txn{}
var knownTxnsLock sync.Mutex

func New(reads, writes []Range, execute Exe) Txn {
	knownTxnsLock.Lock()
	defer knownTxnsLock.Unlock()

	txn := Txn{
		id:      len(knownTxns),
		reads:   reads,
		writes:  writes,
		execute: execute,
	}
	knownTxns[txn.id] = txn
	return txn
}

func (txn Txn) Encode() []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(txn.id))
	return buf
}

func Decode(txn []byte) Txn {
	knownTxnsLock.Lock()
	defer knownTxnsLock.Unlock()

	id := int(binary.LittleEndian.Uint32(txn))
	if _, present := knownTxns[id]; !present {
		panic("transaction not registered")
	}
	return knownTxns[id]
}

func (txn Txn) ReadSet() []Range {
	return txn.reads
}

func (txn Txn) WriteSet() []Range {
	return txn.writes
}

func (txn Txn) Execute(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return txn.execute(reads)
}
