package kvs

import (
	"time"
)

// Row contains one version of a row in a key-value store.
type Row struct {
	Table    string
	Key      []byte
	Modified int64
	Value    []byte
}

// Store is an interface to a multiversion key-value store.
type Store interface {
	Get(table string, key []byte, version int64) Row
	Range(table string, fromKey, untilKey []byte, version int64) []Row
	Put(table string, key, value []byte, version int64)
	PutAsync(table string, key, value []byte, version int64)
	Delete(table string, key []byte, version int64)
	Expire(table string, key []byte, version int64, when time.Time)
}
