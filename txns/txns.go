package txns

import (
	"encoding/json"

	"github.com/georgewfraser/hobbes/storage"
)

type Txn struct {
	Src    string
	Number int64
}

// ReadSet is the set of all ranges that are read (but not written) by txn.
func (txn Txn) ReadSet() []storage.Key {
	switch txn.Src {
	case ReadWriteAB.Src:
		return nil
	case ReadWriteBC.Src:
		return nil
	case ReadWriteCD.Src:
		return nil
	default:
		panic("don't know transaction " + txn.Src)
	}
}

// WriteSet is the set of all ranges that are written (and possibly read) by txn.
func (txn Txn) WriteSet() []storage.Key {
	switch txn.Src {
	case ReadWriteAB.Src:
		return keys(1, "a", "b")
	case ReadWriteBC.Src:
		return keys(1, "b", "c")
	case ReadWriteCD.Src:
		return keys(1, "c", "d")
	default:
		panic("don't know transaction " + txn.Src)
	}
}

// Reader allows an executing transaction to get values from a backing key-value store.
type Reader interface {
	Get(table int32, key []byte) []byte
	Range(table int32, since, until []byte) []storage.Row
}

// Execute runs a transaction against a key-value store.
func (txn Txn) Execute(store Reader) ([]storage.Row, bool) {
	// TODO
	switch txn.Src {
	case ReadWriteAB.Src:
		return writes("a", "A", "b", "B"), false
	case ReadWriteBC.Src:
		return writes("b", "B", "c", "C"), false
	case ReadWriteCD.Src:
		return writes("c", "C", "d", "D"), false
	default:
		panic("don't know transaction " + txn.Src)
	}
}

func keys(table int32, keys ...string) []storage.Key {
	result := make([]storage.Key, len(keys))
	for i, k := range keys {
		result[i] = storage.Key{
			Table: table,
			Key:   []byte(k),
		}
	}
	return result
}

func writes(values ...string) []storage.Row {
	result := make([]storage.Row, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		result[i/2] = storage.Row{
			Key: storage.Key{
				Table: 1,
				Key:   []byte(values[i]),
			},
			Value: storage.Value{
				SharedLocks:    0,
				ExclusiveLocks: 0,
				Value:          []byte(values[i+1]),
			},
		}
	}
	return result
}

var ReadWriteAB = Txn{Src: `Test["a"] = "A"; Test["b"] = "B"; print(Test["a"]); print(Test["b"])`}
var ReadWriteBC = Txn{Src: `Test["b"] = "B"; Test["c"] = "C"; print(Test["b"]); print(Test["c"])`}
var ReadWriteCD = Txn{Src: `Test["c"] = "C"; Test["d"] = "D"; print(Test["c"]); print(Test["d"])`}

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
