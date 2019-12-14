package store

import (
	"fmt"
	"log"

	"github.com/cockroachdb/pebble"
	"github.com/cockroachdb/pebble/vfs"
	"github.com/georgewfraser/calvinist/txns"
)

// Storage provides a GoRPC-compatible wrapper around Storage.
type Storage struct {
	partition int
	db        *pebble.DB
}

// NewStorage connects to a local RocksDB stored in dir.
func NewStorage(partition int, dir string) Storage {
	var s Storage
	s.partition = partition
	s.db = newDB(dir)
	return s
}

func newDB(dir string) *pebble.DB {
	cfg := &pebble.Options{
		Cache:                       pebble.NewCache(1 << 30), // 1 GB
		FS:                          vfs.Default,
		MemTableSize:                64 << 20,
		MemTableStopWritesThreshold: 4,
		MinFlushRate:                4 << 20,
		L0CompactionThreshold:       2,
		L0StopWritesThreshold:       400,
		LBaseMaxBytes:               64 << 20, // 64 MB
		Levels: []pebble.LevelOptions{{
			BlockSize: 32 << 10,
		}},
		Comparer:   pebble.DefaultComparer,
		Merger:     pebble.DefaultMerger,
		DisableWAL: true,
	}
	db, err := pebble.Open(dir, cfg)
	if err != nil {
		panic(err)
	}
	return db
}

var writeAsync = pebble.WriteOptions{
	Sync: false,
}

// Put a row in the DB, overwriting any existing row with the same key.
func (s Storage) Put(row txns.Row) {
	err := s.db.Set(row.Key.Encode(), row.Value.Encode(), &writeAsync)
	if err != nil {
		panic(err)
	}
}

// Get a single row from the DB.
func (s Storage) Get(key txns.Key, reply *txns.Row) error {
	// Read bytes from disk
	bytes, err := s.db.Get(key.Encode())
	if err == pebble.ErrNotFound {
		panic(fmt.Sprintf("%v not found", key))
	}
	if err != nil {
		panic(err)
	}
	// Decode bytes
	var row txns.Row
	row.Key = key
	row.Value = txns.DecodeValue(bytes)
	*reply = row
	return nil
}

// ScanArgs holds the arguments to Storage.Scan.
type ScanArgs struct {
	From, Until txns.Key
}

// Scan a range of rows in the DB.
func (s Storage) Scan(args ScanArgs, reply *[]txns.Row) error {
	if args.From.Table != args.Until.Table {
		panic(fmt.Sprintf("%d != %d", args.From.Table, args.Until.Table))
	}
	iter := s.db.NewIter(&pebble.IterOptions{
		LowerBound: args.From.Encode(),
		UpperBound: args.Until.Encode(),
	})
	defer iter.Close()
	var rows []txns.Row
	for iter.First(); iter.Valid(); iter.Next() {
		key := txns.DecodeKey(iter.Key())
		value := txns.DecodeValue(iter.Value())
		rows = append(rows, txns.Row{
			Key:   key,
			Value: value,
		})
	}
	*reply = rows
	return nil
}

// Close the underlying database.
func (s Storage) Close() {
	err := s.db.Flush()
	if err != nil {
		log.Print(err)
	}
	err = s.db.Close()
	if err != nil {
		log.Print(err)
	}
}
