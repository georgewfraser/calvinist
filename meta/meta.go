package meta

import (
	"hash/fnv"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/storage"
)

// Catalog is an interface onto metadata about the tables in RocksDB.
type Catalog struct {
}

// Partition finds which partition a key is located in
func (cat *Catalog) Partition(key storage.Key, nPartitions int) int {
	hash := fnv.New32a()
	hash.Write(key.Key)
	sum := hash.Sum32()
	return int(sum % uint32(nPartitions))
}

// Connect to the catalog stored in RocksDB.
func Connect(store *pebble.DB) *Catalog {
	return &Catalog{}
}
