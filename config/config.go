package config

import (
	"github.com/cockroachdb/pebble"
	"github.com/cockroachdb/pebble/vfs"
)

// Cluster holds the configuration of a Hobbes cluster.
type Cluster struct {
	Partitions              []Partition
	Store                   *pebble.DB
	Snapshot                int64
	MaxPendingTxns          int
	ExecutionThreadsPerNode int
}

// Partition represents a single node in a Hobbes cluster.
type Partition struct {
	From, Until []byte
}

// Default is the default configuration of a Hobbes cluster.
var Default = Cluster{
	Partitions: []Partition{
		Partition{
			From:  []byte("a"),
			Until: []byte("b"),
		},
		Partition{
			From:  []byte("b"),
			Until: []byte("c"),
		},
		Partition{
			From:  []byte("c"),
			Until: []byte("d"),
		},
		Partition{
			From:  []byte("d"),
			Until: []byte("e"),
		},
	},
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
