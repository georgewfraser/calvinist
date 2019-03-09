package transactions

import (
	"bytes"
	"encoding/json"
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

type mockKeySet [][]byte

func (set mockKeySet) Contains(key []byte) bool {
	for _, candidate := range set {
		if bytes.Equal(candidate, key) {
			return true
		}
	}
	return false
}
func (set mockKeySet) ContainsRange(from, until []byte) bool {
	for _, candidate := range set {
		if bytes.Compare(from, candidate) <= 0 && bytes.Compare(candidate, until) < 0 {
			return true
		}
	}
	return false
}

func ReadSet(transaction []byte) Keys {
	return mockKeySet(Decode(transaction).Reads)
}

func WriteSet(transaction []byte) Keys {
	return mockKeySet(Decode(transaction).Reads)
}
