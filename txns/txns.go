package txns

import (
	"github.com/georgewfraser/hobbes/kvs"
)

// Read allows an executing transaction to get values from a backing key-value store.
type Read interface {
	Get(table string, key []byte) []byte
	Range(table string, since, until []byte) []kvs.Row
}

func writeTest(values ...string) []kvs.Row {
	result := make([]kvs.Row, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		result[i/2] = kvs.Row{
			Table: "Test",
			Key:   []byte(values[i]),
			Value: []byte(values[i+1]),
		}
	}
	return result
}

type Txn string

const ReadWriteAB = Txn(`Test["a"] = "A"; Test["b"] = "B"; print(Test["a"]); print(Test["b"])`)
const ReadWriteBC = Txn(`Test["b"] = "B"; Test["c"] = "C"; print(Test["b"]); print(Test["c"])`)
const ReadWriteCD = Txn(`Test["c"] = "C"; Test["d"] = "D"; print(Test["c"]); print(Test["d"])`)
const Hello = Txn(`Test["a"] = "Hello, world!"; print(Test["a"])`)

func Encode(txn Txn) []byte {
	return []byte(string(txn))
}

func Decode(txn []byte) Txn {
	return Txn(string(txn))
}

func Reads(src Txn) []Range {
	// TODO
	switch src {
	case ReadWriteAB:
		return []Range{
			Range{
				Table: "Test",
				Since: []byte("a"),
				Until: []byte("c"),
			},
		}
	case ReadWriteBC:
		return []Range{
			Range{
				Table: "Test",
				Since: []byte("b"),
				Until: []byte("d"),
			},
		}
	case ReadWriteCD:
		return []Range{
			Range{
				Table: "Test",
				Since: []byte("c"),
				Until: []byte("e"),
			},
		}
	case Hello:
		return []Range{
			Range{
				Table: "Test",
				Since: []byte("a"),
				Until: []byte("b"),
			},
		}
	default:
		panic("don't know transaction " + src)
	}
}

func Writes(src Txn) []Range {
	// TODO
	return Reads(src)
}

// Execute runs a lua transaction against a key-value store.
func Execute(src Txn, read Read) ([]kvs.Row, bool) {
	// TODO
	switch src {
	case ReadWriteAB:
		return writeTest("a", "A", "b", "B"), false
	case ReadWriteBC:
		return writeTest("b", "B", "c", "C"), false
	case ReadWriteCD:
		return writeTest("c", "C", "d", "D"), false
	case Hello:
		return writeTest("a", "A"), false
	default:
		panic("don't know transaction " + src)
	}
}
