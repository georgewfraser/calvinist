package tuple

import (
	"math"
	"math/big"
)

type int128 struct {
	neg    bool
	lo, hi uint64
}

func (num int128) equal(other int128) bool {
	return num.lo == other.lo && num.hi == other.hi && num.neg == other.neg
}

func (num int128) encode() (varint []byte) {
	// Multiple absolute value by 2
	hi := num.hi<<1 | num.lo>>63
	lo := num.lo << 1
	// Subtract 1 if num is negative. This produces the "zigzag" encoding:
	//  0 => 0
	//  -1 => 1
	//  1 => 2
	//  -2 => 3
	//  2 => 4
	if num.neg {
		if lo == 0 {
			hi -= 1
			lo = math.MaxUint64 - 1
		} else {
			lo -= 1
		}
	}
	// Break up binary representation into 7-bit chunks.
	// We start out with 128 bits spread across two 64-bit numbers:
	//   12345678 12345678 12345678 12345678 12345678 12345678 12345678 12345678
	//   12345678 12345678 12345678 12345678 12345678 12345678 12345678 12345678
	// The 7-bit borders fall like this:
	//   1234567 8123456 7812345 6781234 5678123 4567812 3456781 2345678 1234567 8...
	// ...123456 7812345 6781234 5678123 4567812 3456781 2345678 1234567 8123456 78
	var buf [19]byte
	// Copy 63 bits from lo
	for i := 0; i < 9; i++ {
		buf[i] = byte(lo) & 0b01111111
		lo >>= 7
	}
	// Copy 1 bit from lo and 6 bits from hi
	buf[9] = byte(lo)&0b00000001 | byte(hi<<1)&0b01111110
	hi >>= 6
	// Copy 58 bits from hi
	for i := 10; i < 19; i++ {
		buf[i] = byte(hi) & 0b01111111
		hi >>= 7
	}
	// Figure out how many non-zero bytes there are
	n := 0
	for i := 0; i < 19; i++ {
		if buf[i] != 0 {
			n = i + 1
		}
	}
	for i := 0; i < n-1; i++ {
		buf[i] |= 0b10000000
	}
	return buf[:n]
}

func decodeInt128(varint []byte) int128 {
	var lo, hi uint64
	// Copy last 2 bits to hi
	if len(varint) >= 19 {
		hi <<= 2
		hi |= uint64(varint[18] & 0b00000011)
	}
	// Copy 56 bits to hi
	for i := min(17, len(varint)-1); i >= 10; i-- {
		hi <<= 7
		hi |= uint64(0b01111111 & varint[i])
	}
	// Copy 6 bits to hi and 1 bit to lo
	if len(varint) >= 10 {
		hi <<= 6
		hi |= uint64(0b01111110&varint[9]) >> 1
		lo <<= 1
		lo |= uint64(0b00000001 & varint[9])
	}
	// Copy 63 bits to lo
	for i := min(8, len(varint)-1); i >= 0; i-- {
		lo <<= 7
		lo |= uint64(0b01111111 & varint[i])
	}
	// If number is odd, add one, and remember the number is negative:
	var neg bool
	if lo&1 != 0 {
		neg = true
		if lo == math.MaxUint64 {
			lo = 0
			hi += 1
		} else {
			lo += 1
		}
	}
	// Divide by 2
	lo = (hi&1)<<63 | lo>>1
	hi = hi >> 1
	return int128{neg, lo, hi}
}

func min(i, j int) int {
	if i < j {
		return i
	}
	return j
}

func (num int128) bigInt() *big.Int {
	var i big.Int
	i.SetBits([]big.Word{big.Word(num.lo), big.Word(num.hi)})
	return &i
}

func bigInt128(n *big.Int) int128 {
	var num int128
	words := n.Bits()
	switch len(words) {
	case 0:
		// Nothing to do
	case 1:
		num.lo = uint64(words[0])
	case 2:
		num.lo, num.hi = uint64(words[0]), uint64(words[1])
	default:
		panic("overflow")
	}
	num.neg = n.Sign() < 0
	return num
}
