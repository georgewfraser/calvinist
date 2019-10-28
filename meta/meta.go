package meta

import (
	"hash/fnv"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/storage"
)

type Catalog struct {
}

func (cat *Catalog) Partition(key storage.Key, partitions int) int {
	hash := fnv.New32a()
	hash.Write(key.Key)
	sum := hash.Sum32()
	return int(sum % uint32(partitions))
}

func Connect(store *pebble.DB) *Catalog {
	return &Catalog{}
}
