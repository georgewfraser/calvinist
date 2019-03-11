package transactions

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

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

func Global(slot byte, local uint64) uint64 {
	// Max 2^56 ticks
	if local >= 1<<56 {
		panic(fmt.Sprintf("tick %d is too large", local))
	}
	return local*256 + uint64(slot)
}

func Local(global uint64) uint64 {
	return global / 256
}

func Slot(global uint64) uint64 {
	return global % 256
}

func Key(global uint64) []byte {
	local := Local(global)
	slot := Slot(global)
	// Reverse order so consecutive transactions within a slot are next to each other,
	// different slots are far apart in the keyspace
	reverse := uint64(slot)*(2^56) + local
	bs := make([]byte, 8)
	binary.BigEndian.PutUint64(bs, reverse)
	return bs
}

const SlotThroughput = 10000
const TickSizeNs = 1000000 / SlotThroughput

func Duration(since, until uint64) time.Duration {
	since = Local(since) * TickSizeNs
	until = Local(until) * TickSizeNs
	return time.Duration(until - since)
}
