package storage

import (
	"fmt"

	"github.com/cockroachdb/pebble"
)

// Scan a range of rows in the DB.
func Scan(store *pebble.DB, from, until Key) *pebble.Iterator {
	if from.Table != until.Table {
		panic(fmt.Sprintf("%d != %d", from.Table, until.Table))
	}
	return store.NewIter(&pebble.IterOptions{
		LowerBound: from.Encode(),
		UpperBound: until.Encode(),
	})
}

// Get a single row from the DB.
func Get(store *pebble.DB, key Key) Row {
	bytes, err := store.Get(key.Encode())
	if err == pebble.ErrNotFound {
		panic(fmt.Sprintf("%v not found", key))
	}
	if err != nil {
		panic(err)
	}
	value := DecodeValue(bytes)
	return Row{key, value}
}

var writeAsync = pebble.WriteOptions{
	Sync: false,
}

// Put a row in the DB, overwriting any existing row with the same key.
func Put(store *pebble.DB, row Row) {
	store.Set(row.Key.Encode(), row.Value.Encode(), &writeAsync)
}
