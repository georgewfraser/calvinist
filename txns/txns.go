package txns

import (
	"encoding/json"

	"github.com/georgewfraser/hobbes/storage"
)

type Txn struct {
	Src    string
	Number int64
}

func (txn Txn) Reads() []storage.Range {
	switch txn.Src {
	case ReadWriteAB.Src:
		return []storage.Range{
			storage.Range{
				Table: 1,
				From:  []byte("a"),
				Until: []byte("c"),
			},
		}
	case ReadWriteBC.Src:
		return []storage.Range{
			storage.Range{
				Table: 1,
				From:  []byte("b"),
				Until: []byte("d"),
			},
		}
	case ReadWriteCD.Src:
		return []storage.Range{
			storage.Range{
				Table: 1,
				From:  []byte("c"),
				Until: []byte("e"),
			},
		}
	case Hello.Src:
		return []storage.Range{
			storage.Range{
				Table: 1,
				From:  []byte("a"),
				Until: []byte("b"),
			},
		}
	default:
		panic("don't know transaction " + txn.Src)
	}
}

func (txn Txn) Writes() []storage.Range {
	// TODO
	return txn.Reads()
}

// Reader allows an executing transaction to get values from a backing key-value store.
type Reader interface {
	Get(table int32, key []byte) []byte
	Range(table int32, since, until []byte) []storage.Row
}

type Write struct {
	Table      int32
	Key, Value []byte
}

// Execute runs a transaction against a key-value store.
func (txn Txn) Execute(store Reader) ([]Write, bool) {
	// TODO
	switch txn.Src {
	case ReadWriteAB.Src:
		return writeTest("a", "A", "b", "B"), false
	case ReadWriteBC.Src:
		return writeTest("b", "B", "c", "C"), false
	case ReadWriteCD.Src:
		return writeTest("c", "C", "d", "D"), false
	case Hello.Src:
		return writeTest("a", "A"), false
	default:
		panic("don't know transaction " + txn.Src)
	}
}

func writeTest(values ...string) []Write {
	result := make([]Write, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		result[i/2] = Write{
			Table: 1,
			Key:   []byte(values[i]),
			Value: []byte(values[i+1]),
		}
	}
	return result
}

var ReadWriteAB = Txn{Src: `Test["a"] = "A"; Test["b"] = "B"; print(Test["a"]); print(Test["b"])`}
var ReadWriteBC = Txn{Src: `Test["b"] = "B"; Test["c"] = "C"; print(Test["b"]); print(Test["c"])`}
var ReadWriteCD = Txn{Src: `Test["c"] = "C"; Test["d"] = "D"; print(Test["c"]); print(Test["d"])`}
var Hello = Txn{Src: `Test["a"] = "Hello, world!"; print(Test["a"])`}

func Encode(txns []Txn) string {
	// TODO JSON is not a very efficient format
	bs, err := json.Marshal(txns)
	if err != nil {
		panic(err)
	}
	return string(bs)
}

func Decode(text string) []Txn {
	var txns []Txn
	json.Unmarshal([]byte(text), &txns)
	return txns
}
