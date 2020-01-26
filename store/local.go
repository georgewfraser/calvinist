package store

import (
	"bytes"

	"github.com/cockroachdb/pebble"
)

type local struct {
	db *pebble.DB
}

func (store local) Get(key []byte) []byte {
	value, err := store.db.Get(key)
	if err != nil {
		panic(err.Error() + " (" + string(key) + ")")
	}
	return value
}
func (store local) Next(prev []byte) (key, value []byte) {
	iter := store.db.NewIter(&pebble.IterOptions{
		LowerBound: prev,
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		if !bytes.Equal(iter.Key(), prev) {
			return iter.Key(), iter.Value()
		}
	}
	return nil, nil
}
func (store local) Put(key, value []byte) {
	store.db.Set(key, value, &writeAsync)
}
func (store local) Delete(key []byte) {
	store.db.Delete(key, &writeAsync)
}
func (store local) Flush() {
	store.db.Flush()
}
func (store local) Close() {
	store.db.Close()
}

func Open(dir string) Interface {
	db := newDB(dir)
	return local{db}
}
