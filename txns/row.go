package txns

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/fnv"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/globals"
)

// Key specifies one version of a row in a key-value store.
type Key struct {
	Table int32
	Key   []byte
}

// Value holds the value of a single row, plus the locks.
type Value struct {
	SharedLocks, ExclusiveLocks uint16
	Value                       []byte
}

// Row contains one version of a row in a key-value store.
type Row struct {
	Key
	Value
}

// NotFound indicates there is no row matching the requested key.
var NotFound Row

// Encode a key as bytes.
func (k Key) Encode() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, k.Table)
	binary.Write(&buf, binary.LittleEndian, k.Key)
	return buf.Bytes()
}

func copyBytes(bs []byte) []byte {
	cp := make([]byte, len(bs))
	copy(cp, bs)
	return cp
}

// DecodeKey is the inverse of Key.Encode()
func DecodeKey(bs []byte) Key {
	return Key{
		Table: int32(binary.LittleEndian.Uint32(bs[:4])),
		Key:   copyBytes(bs[4:]),
	}
}

// Partition that key belongs in.
func (k Key) Partition() int {
	hash := fnv.New32a()
	hash.Write(k.Key)
	sum := hash.Sum32()
	return int(sum % uint32(globals.P))
}

// Hash a key.
func (k Key) Hash() uint32 {
	hash := fnv.New32a()
	hash.Write(k.Key)
	return hash.Sum32()
}

// String representation of key.
func (k Key) String() string {
	return fmt.Sprintf("%d.%s", k.Table, pebble.DefaultComparer.Format(k.Key))
}

// Encode a value as bytes.
func (v Value) Encode() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, v.SharedLocks)
	binary.Write(&buf, binary.LittleEndian, v.ExclusiveLocks)
	binary.Write(&buf, binary.LittleEndian, v.Value)
	return buf.Bytes()
}

// Equal reports if two keys are equal.
func (k Key) Equal(l Key) bool {
	return k.Table == l.Table && bytes.Equal(k.Key, l.Key)
}

func (k Key) Compare(l Key) int {
	if k.Table < l.Table {
		return -1
	}
	if k.Table > l.Table {
		return 1
	}
	return bytes.Compare(k.Key, l.Key)
}

func (k Key) Between(since, until Key) bool {
	return since.Compare(k) <= 0 && k.Compare(until) < 0
}

// DecodeValue is the inverse of Value.Encode()
func DecodeValue(bs []byte) Value {
	return Value{
		SharedLocks:    binary.LittleEndian.Uint16(bs[:2]),
		ExclusiveLocks: binary.LittleEndian.Uint16(bs[2:4]),
		Value:          copyBytes(bs[4:]),
	}
}

// String representation of value.
func (v Value) String() string {
	return fmt.Sprintf("%s", pebble.DefaultComparer.Format(v.Value))
}

// String representation of row.
func (row Row) String() string {
	return fmt.Sprintf("%s = %s", row.Key.String(), row.Value.String())
}
