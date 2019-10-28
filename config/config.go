package config

import (
	"github.com/cockroachdb/pebble"
	"github.com/cockroachdb/pebble/vfs"
)

// Cluster holds the configuration of a Hobbes cluster.
type Cluster struct {
	Partitions              int
	Store                   *pebble.DB
	Snapshot                int64
	MaxPendingTxns          int
	ExecutionThreadsPerNode int
}

// Default is the default configuration of a Hobbes cluster.
var Default = Cluster{
	Partitions:              4,
	Store:                   testDB(),
	Snapshot:                0,
	MaxPendingTxns:          100,
	ExecutionThreadsPerNode: 4,
}

const testCacheSize = 1 << 30 // 1 GB

// TODO this sometimes panics with "resource temporarily unavailable"
func testDB() *pebble.DB {
	cfg := &pebble.Options{
		Cache:                       pebble.NewCache(testCacheSize),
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
	db, err := pebble.Open("../.rocksdb", cfg)
	if err != nil {
		panic(err)
	}
	return db
}
