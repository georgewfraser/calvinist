package txns

import (
	"encoding/json"

	"github.com/georgewfraser/hobbes/storage"
)

type Txn struct {
	Reads, Writes []string
	Number        int64
}

// ReadSet is the set of all ranges that are read (but not written) by txn.
func (txn Txn) ReadSet() []storage.Key {
	return keys(txn.Reads)
}

// WriteSet is the set of all ranges that are written (and possibly read) by txn.
func (txn Txn) WriteSet() []storage.Key {
	return keys(txn.Writes)
}

// Reader allows an executing transaction to get values from a backing key-value store.
type Reader interface {
	Get(table int32, key []byte) []byte
	Range(table int32, since, until []byte) []storage.Row
}

// Execute runs a transaction against a key-value store.
func (txn Txn) Execute(store Reader) ([]storage.Row, bool) {
	writes := make([]storage.Row, len(txn.Writes))
	for i, k := range txn.Writes {
		var row storage.Row
		row.Key.Table = 1
		row.Key.Key = []byte(k)
		row.Value.Value = []byte("X")
		writes[i] = row
	}
	return writes, false
}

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

func keys(keyStrings []string) []storage.Key {
	keys := make([]storage.Key, len(keyStrings))
	for i, k := range keyStrings {
		keys[i] = storage.Key{
			Table: 1,
			Key:   []byte(k),
		}
	}
	return keys
}

var Write0a, Write0e, Write0i = testTxn("a"), testTxn("e"), testTxn("i")
var Write1b, Write1f, Write1j = testTxn("b"), testTxn("f"), testTxn("j")

func testTxn(key string) Txn {
	return Txn{
		Writes: []string{key},
	}
}
