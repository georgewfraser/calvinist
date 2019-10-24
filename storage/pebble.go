package storage

import (
	"github.com/cockroachdb/pebble"
	"github.com/cockroachdb/pebble/vfs"
)

const testCacheSize = 1 << 30 // 1 GB

func CreateTestDb() *pebble.DB {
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
		Comparer: pebble.DefaultComparer,
		Merger:   pebble.DefaultMerger,
	}
	db, err := pebble.Open("../.rocksdb", cfg)
	if err != nil {
		panic(err)
	}
	return db
}
