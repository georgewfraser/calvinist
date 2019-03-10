package transactions

import (
	"bytes"
	"encoding/json"

	"github.com/georgewfraser/hobbes/kvs"
)

type Keys interface {
	Contains(key []byte) bool
	ContainsRange(from, until []byte) bool
}

type MockTransaction struct {
	Reads, Writes [][]byte
}

func Encode(txn MockTransaction) []byte {
	buffer := bytes.Buffer{}
	encoder := json.NewEncoder(&buffer)
	encoder.Encode(txn)
	return buffer.Bytes()
}

func Decode(txn []byte) MockTransaction {
	var result MockTransaction
	buffer := bytes.Buffer{}
	decoder := json.NewDecoder(&buffer)
	buffer.Write(txn)
	decoder.Decode(&result)
	return result
}

func Contains(set [][]byte, key []byte) bool {
	for _, candidate := range set {
		if bytes.Equal(candidate, key) {
			return true
		}
	}
	return false
}
func ContainsRange(set [][]byte, from, until []byte) bool {
	for _, candidate := range set {
		if bytes.Compare(from, candidate) <= 0 && bytes.Compare(candidate, until) < 0 {
			return true
		}
	}
	return false
}

func ReadSet(transaction []byte) [][]byte {
	return Decode(transaction).Reads
}

func WriteSet(transaction []byte) [][]byte {
	return Decode(transaction).Writes
}

func Execute(transaction []byte, readSet []kvs.Row) (writes []kvs.Row, aborted bool) {
	panic("TODO")
}
