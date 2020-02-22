package tuple

import (
	"bytes"
	"encoding/binary"
)

func writeInt(x int64) []byte {
	var buf [binary.MaxVarintLen64]byte
	// Zigzag encoding
	ux := uint64(x) << 1
	if x < 0 {
		ux = ^ux
	}
	// Convert least-significant to most-significant
	i := len(buf) - 1
	// Last byte has continuation bit set to 0
	buf[i] = byte(ux & 0b01111111)
	ux >>= 7
	for ux > 0 {
		i--
		buf[i] = byte(ux) | 0x80
		ux >>= 7
	}
	return buf[i:]
}

func readInt(in *bytes.Reader) int64 {
	buf := readIntBytes(in)
	var ux uint64
	// Convert most-significant to least-significant
	for _, b := range buf {
		ux <<= 7
		ux |= uint64(b & 0b01111111)
	}
	x := int64(ux >> 1)
	if ux&1 != 0 {
		x = ^x
	}
	return x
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
