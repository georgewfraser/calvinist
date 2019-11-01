package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/cockroachdb/pebble"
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
func DecodeKey(bytes []byte) Key {
	return Key{
		Table: int32(binary.LittleEndian.Uint32(bytes[:4])),
		Key:   copyBytes(bytes[4:]),
	}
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

// DecodeValue is the inverse of Value.Encode()
func DecodeValue(bytes []byte) Value {
	return Value{
		SharedLocks:    binary.LittleEndian.Uint16(bytes[:2]),
		ExclusiveLocks: binary.LittleEndian.Uint16(bytes[2:4]),
		Value:          copyBytes(bytes[4:]),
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
