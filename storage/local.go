package storage

import (
	"fmt"
	"log"
	"net/rpc"

	"github.com/cockroachdb/pebble"
	"github.com/cockroachdb/pebble/vfs"
	"github.com/georgewfraser/hobbes/txns"
)

// Local provides access to a Local database holding one partition of rows.
type Local struct {
	partition int
	db        *pebble.DB
}

// NewLocal connects to a local RocksDB stored in dir.
func NewLocal(partition int, dir string, server *rpc.Server) Local {
	var store Local
	store.partition = partition
	store.db = newDB(dir)
	server.Register(Storage{store})
	return store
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
func (store Local) Put(row txns.Row) {
	err := store.db.Set(row.Key.Encode(), row.Value.Encode(), &writeAsync)
	if err != nil {
		panic(err)
	}
}

// Get a single row from the DB.
func (store Local) Get(key txns.Key) txns.Row {
	// Read bytes from disk
	bytes, err := store.db.Get(key.Encode())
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
	return row
}

// Scan a range of rows in the DB.
func (store Local) Scan(from, until txns.Key) []txns.Row {
	if from.Table != until.Table {
		panic(fmt.Sprintf("%d != %d", from.Table, until.Table))
	}
	iter := store.db.NewIter(&pebble.IterOptions{
		LowerBound: from.Encode(),
		UpperBound: until.Encode(),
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
	return rows
}

// Close the underlying database.
func (store Local) Close() {
	err := store.db.Flush()
	if err != nil {
		log.Print(err)
	}
	err = store.db.Close()
	if err != nil {
		log.Print(err)
	}
}
