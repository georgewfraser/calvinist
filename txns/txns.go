package txns

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"sort"
	"strings"
)

const MaxTransactionSize = 65535

// Txn represents a deterministic transaction that can be executed against a key-value store.
type Txn struct {
	Number     int64
	Contents   string
	IsAnalyzed bool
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
	var mock mockTxn
	err := json.Unmarshal([]byte(x.Contents), &mock)
	if err != nil {
		panic(err)
	}
	x.ReadSet = keys(mock.Reads)
	x.WriteSet = keys(mock.Writes)
	x.IsAnalyzed = true
}

func keys(ss []string) []Key {
	var ks []Key
	for _, s := range ss {
		var k Key
		k.Table = 1
		k.Key = []byte(s)
		ks = append(ks, k)
	}
	return ks
}

func (x *Txn) ActiveParticipants() []int {
	set := make(map[int]bool)
	for _, k := range x.WriteSet {
		set[k.Partition()] = true
	}
	list := make([]int, len(set))
	i := 0
	for p := range set {
		list[i] = p
		i++
	}
	sort.Ints(list)
	return list
}

// Execute runs a transaction against a key-value store.
func (x *Txn) Execute(store Reader) ([]Row, bool) {
	if !x.IsAnalyzed {
		panic("transaction has not been analyzed")
	}
	for _, k := range x.ReadSet {
		store.Get(k)
	}
	writes := make([]Row, len(x.WriteSet))
	for i, k := range x.WriteSet {
		writes[i] = Row{k, []byte("X")}
	}
	return writes, false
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

type mockTxn struct {
	Reads, Writes []string
}

var Write0a, Write0e, Write0i = mockFactory("", "a"), mockFactory("", "e"), mockFactory("", "i")
var Write1b, Write1f, Write1j = mockFactory("", "b"), mockFactory("", "f"), mockFactory("", "j")

func mockFactory(reads, writes string) func() *Txn {
	return func() *Txn {
		return MockTxn(reads, writes)
	}
}

var nextTxn int64 = 0

func MockTxn(reads, writes string) *Txn {
	var mock mockTxn
	mock.Reads = strings.Split(reads, "")
	mock.Writes = strings.Split(writes, "")
	json, err := json.Marshal(mock)
	if err != nil {
		panic(err)
	}
	var x Txn
	x.Number = nextTxn
	x.Contents = string(json)
	x.Analyze(nil)
	nextTxn++
	return &x
}
