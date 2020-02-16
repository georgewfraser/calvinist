package tuple

import (
	"bytes"
	"encoding/binary"
)

func writeInt(i int64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutVarint(buf[:], i)
	return buf[:n]
}

func readInt(in *bytes.Reader) int64 {
	i, _ := binary.Varint(readIntBytes(in))
	return i
}

func readIntBytes(in *bytes.Reader) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := 0
	for {
		buf[n], _ = in.ReadByte()
		n++
		if (buf[n-1] & 0b10000000) == 0 {
			return buf[:n]
		}
	}
}
