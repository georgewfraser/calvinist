package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/cockroachdb/pebble"
)

// Key specifies one version of a row in a key-value store.
type Key struct {
	Table    int32
	Key      []byte
	Modified int64
}

const sizeOfModified = 8

// Row contains one version of a row in a key-value store.
type Row struct {
	// TODO eliminate Modified, it doesn't make sense in the way Row is used
	Key
	Value []byte
}

func Prefix(key []byte) []byte {
	return key[:len(key)-sizeOfModified]
}

func Suffix(key []byte) []byte {
	return key[len(key)-sizeOfModified:]
}

var Comparer = &pebble.Comparer{
	Compare: func(a, b []byte) int {
		compareKey := bytes.Compare(Prefix(a), Prefix(b))
		if compareKey != 0 {
			return compareKey
		}
		// Reverse order so later versions come first
		return bytes.Compare(Suffix(b), Suffix(a))
	},
	Equal:          bytes.Equal,
	AbbreviatedKey: pebble.DefaultComparer.AbbreviatedKey,
	Format: func(key []byte) fmt.Formatter {
		return FormatKey(key)
	},
	Separator: pebble.DefaultComparer.Separator,
	Split: func(a []byte) int {
		return len(a) - sizeOfModified
	},
	Successor: pebble.DefaultComparer.Successor,
	Name:      "hobbes.KeyComparer",
}

func (k Key) Encode() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, k.Table)
	binary.Write(&buf, binary.LittleEndian, k.Key)
	binary.Write(&buf, binary.LittleEndian, k.Modified)
	return buf.Bytes()
}

func (k Key) Prefix() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, k.Table)
	binary.Write(&buf, binary.LittleEndian, k.Key)
	return buf.Bytes()
}

func (k Key) Format() string {
	return fmt.Sprintf("%d.%s@%d", k.Table, pebble.DefaultComparer.Format(k.Key), k.Modified)
}

func DecodeKey(keyBytes []byte) Key {
	return Key{
		Table:    int32(binary.LittleEndian.Uint32(keyBytes[:4])),
		Key:      keyBytes[4 : len(keyBytes)-sizeOfModified],
		Modified: int64(binary.LittleEndian.Uint64(keyBytes[len(keyBytes)-sizeOfModified:])),
	}
}

func DecodeRow(keyBytes []byte, value []byte) Row {
	return Row{
		Key:   DecodeKey(keyBytes),
		Value: value,
	}
}

type FormatKey []byte

func (bs FormatKey) Format(s fmt.State, c rune) {
	key := DecodeKey(bs)
	text := key.Format()
	s.Write([]byte(text))
}
