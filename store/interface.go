package store

import "github.com/cockroachdb/pebble"

// Interface allows us to switch between storage implementations for different phases of a transaction.
// In the planning phase, we use ???.
// In the optimistic-lock-location-prediction phase, we use a low-isolation, global view of the database that discards writes.
// In the execution phase, we use a prefetched copy of the keys used by the transaction, and we buffer writes.
type Interface interface {
	Get(key []byte) ([]byte, error)
	Set(key, value []byte) error
	NewIter(o *pebble.IterOptions) *pebble.Iterator
	Delete(key []byte) error
	Flush() error
	Close() error
}
