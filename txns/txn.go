package txns

import "github.com/georgewfraser/hobbes/kvs"

// Txn is a transaction that can analyzed and executed deterministically.
type Txn struct {
	src           string
	reads, writes []Range
}

func New(src string) Txn {
	return Txn{
		src:    src,
		reads:  analyzeReads(src),
		writes: analyzeWrites(src),
	}
}

func (txn Txn) Encode() string {
	return txn.src
}

func Decode(txn string) Txn {
	return Txn{
		src:    txn,
		reads:  analyzeReads(txn),
		writes: analyzeWrites(txn),
	}
}

func (txn Txn) Reads() []Range {
	return txn.reads
}

func (txn Txn) Writes() []Range {
	return txn.writes
}

func (txn Txn) Execute(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return execute(txn.src, reads)
}
