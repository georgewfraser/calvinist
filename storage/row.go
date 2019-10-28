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

type Value struct {
	SharedLocks, ExclusiveLocks uint16
	Value                       []byte
}

// Row contains one version of a row in a key-value store.
type Row struct {
	Key
	Value
}

var Comparer = &pebble.Comparer{
	Compare:        bytes.Compare,
	Equal:          bytes.Equal,
	AbbreviatedKey: pebble.DefaultComparer.AbbreviatedKey,
	Format: func(key []byte) fmt.Formatter {
		return FormatKey(key)
	},
	Separator: pebble.DefaultComparer.Separator,
	Successor: pebble.DefaultComparer.Successor,
	Name:      "hobbes.KeyComparer",
}

func (k Key) Encode() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, k.Table)
	binary.Write(&buf, binary.LittleEndian, k.Key)
	return buf.Bytes()
}

func (k Key) Format() string {
	return fmt.Sprintf("%d.%s", k.Table, pebble.DefaultComparer.Format(k.Key))
}

func DecodeKey(bytes []byte) Key {
	return Key{
		Table: int32(binary.LittleEndian.Uint32(bytes[:4])),
		Key:   bytes[4:],
	}
}

func (v Value) Encode() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, v.SharedLocks)
	binary.Write(&buf, binary.LittleEndian, v.ExclusiveLocks)
	binary.Write(&buf, binary.LittleEndian, v.Value)
	return buf.Bytes()
}

func (v Value) Format() string {
	return fmt.Sprintf("%s", pebble.DefaultComparer.Format(v.Value))
}

func (row Row) Format() string {
	return fmt.Sprintf("%s = %s", row.Key.Format(), row.Value.Format())
}

func DecodeValue(bytes []byte) Value {
	return Value{
		SharedLocks:    binary.LittleEndian.Uint16(bytes[:2]),
		ExclusiveLocks: binary.LittleEndian.Uint16(bytes[2:4]),
		Value:          bytes[4:],
	}
}

func DecodeRow(keyBytes []byte, valueBytes []byte) Row {
	return Row{
		Key:   DecodeKey(keyBytes),
		Value: DecodeValue(valueBytes),
	}
}

type FormatKey []byte

func (bs FormatKey) Format(s fmt.State, c rune) {
	key := DecodeKey(bs)
	text := key.Format()
	s.Write([]byte(text))
}
