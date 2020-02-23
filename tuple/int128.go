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
	//   12 3456781 2345678 1234567 8123456 7812345 6781234 5678123 4567812 345678...
	//   ...1 2345678 1234567 8123456 7812345 6781234 5678123 4567812 3456781 2345678
	var buf [19]byte
	// Start with the least significant bit and move from right to left
	i := 18
	// Last byte has continuation bit set to 0
	buf[i] = byte(lo) & 0b01111111
	lo >>= 7
	// Copy up to 8 bytes from lo.
	for i > 10 && (lo > 0 || hi > 0) {
		i--
		buf[i] = byte(lo)&0b01111111 | 0b10000000
		lo >>= 7
	}
	// Deal with "tweener" byte than crosses hi and lo
	if lo > 0 || hi > 0 {
		i--
		buf[i] = byte(hi<<1)&0b01111110 | byte(lo)&0b00000001 | 0b10000000
		hi >>= 6
	}
	// Copy up to 9 bytes from hi
	for hi > 0 {
		i--
		buf[i] = byte(hi)&0b01111111 | 0b10000000
		hi >>= 7
	}
	return buf[i:]
}

func decodeInt128(varint []byte) int128 {
	var lo, hi uint64
	// Start with the most significant bit and move from left to right.
	i := 0
	// Copy up to 9 bytes to hi
	for len(varint) > i+10 {
		hi <<= 7
		hi |= uint64(varint[i] & 0b01111111)
		i++
	}
	// Deal with "tweener" byte that crosses hi and lo
	if len(varint) > 9 {
		hi <<= 6
		hi |= uint64(varint[i] & 0b00111111)
		lo <<= 1
		lo |= uint64(varint[i] & 0b00000001)
		i++
	}
	// Copy up to 9 bytes to lo
	for len(varint) > i {
		lo <<= 7
		lo |= uint64(varint[i] & 0b01111111)
		i++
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
