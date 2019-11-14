package txns

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

const MaxTransactionSize = 65535

// Txn represents a deterministic transaction that can be executed against a key-value store.
type Txn struct {
	Number   int64
	Contents string
	// ReadSet contains all the keys that we expect this transaction to read, not including any keys in WriteSet.
	ReadSet []Key
	// WriteSet contains all the keys that we expect this transaction to write.
	WriteSet []Key
}

// Reader allows an executing transaction to get values from a key-value store.
type Reader interface {
	Get(key Key) Row
	Scan(from, until Key) []Row
}

// Analyze the reads and writes of a transaction
func (x *Txn) Analyze(store Reader) {
	var k Key
	k.Table = 1
	k.Key = []byte(x.Contents)
	x.ReadSet = []Key{}
	x.WriteSet = []Key{k}
}

// Execute runs a transaction against a key-value store.
func (x *Txn) Execute(store Reader) ([]Row, bool) {
	x.assertAnalyzed()
	var writes [1]Row
	writes[0].Key.Table = 1
	writes[0].Key.Key = []byte(x.Contents)
	writes[0].Value.Value = []byte("X")
	return writes[:], false
}

func (x *Txn) assertAnalyzed() {
	if x.ReadSet == nil || x.WriteSet == nil {
		panic("transaction has not been analyzed")
	}
}

const headerSize = 8 + 2
const footerSize = 4

// Encode transaction in the format:
//  +-------------+-----------+-----------------+----------+
//  | Number (8B) | Size (2B) | Contents (Size) | CRC (4B) |
//  +-------------+-----------+-----------------+----------+
// Read and write sets are not stored.
func (x *Txn) Encode(out io.Writer) int {
	contents := []byte(x.Contents)
	size := len(contents)
	// Write header
	var header [headerSize]byte
	binary.LittleEndian.PutUint64(header[0:8], uint64(x.Number))
	binary.LittleEndian.PutUint16(header[8:10], uint16(size))
	_, err := out.Write(header[:])
	if err != nil {
		panic(err)
	}
	// Write contents
	_, err = out.Write(contents)
	if err != nil {
		panic(err)
	}
	// Write footer
	var footer [footerSize]byte
	hash := crc32.NewIEEE()
	hash.Write(header[:])
	hash.Write(contents)
	binary.LittleEndian.PutUint32(footer[:], hash.Sum32())
	_, err = out.Write(footer[:])
	if err != nil {
		panic(err)
	}
	return headerSize + size + footerSize
}

// Decode transaction createx by x.Encode(out).
// Read and write sets will be empty.
func Decode(in io.Reader) (*Txn, error) {
	var x Txn
	// Read header
	var header [headerSize]byte
	_, err := in.Read(header[:])
	if err != nil {
		return &x, err
	}
	x.Number = int64(binary.LittleEndian.Uint64(header[0:8]))
	size := binary.LittleEndian.Uint16(header[8:10])
	// Read contents
	contents := make([]byte, size)
	_, err = in.Read(contents)
	if err != nil {
		return &x, err
	}
	x.Contents = string(contents)
	// Read footer
	var footer [footerSize]byte
	_, err = in.Read(footer[:])
	if err != nil {
		return &x, err
	}
	crc := binary.LittleEndian.Uint32(footer[:])
	// Checksum
	hash := crc32.NewIEEE()
	hash.Write(header[:])
	hash.Write(contents)
	if hash.Sum32() != crc {
		return &x, ErrCorrupt
	}
	return &x, nil
}

// ErrCorrupt indicates the checksum of an encoded transaction did not match.
var ErrCorrupt = errors.New("record is corrupted")

var Write0a, Write0e, Write0i = newTxn("a"), newTxn("e"), newTxn("i")
var Write1b, Write1f, Write1j = newTxn("b"), newTxn("f"), newTxn("j")

func newTxn(contents string) func() *Txn {
	return func() *Txn {
		var x Txn
		x.Contents = contents
		x.Analyze(nil)
		return &x
	}
}
