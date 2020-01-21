package store

import (
	"bytes"
	"io/ioutil"
	"os"

	"github.com/cockroachdb/pebble"
)

type mockStore struct {
	db *pebble.DB
}

func (store mockStore) Get(key []byte) []byte {
	value, err := store.db.Get(key)
	if err != nil {
		panic(err.Error() + " (" + string(key) + ")")
	}
	return value
}
func (store mockStore) Next(prev []byte) (key, value []byte) {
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
func (store mockStore) Put(key, value []byte) {
	store.db.Set(key, value, &writeAsync)
}
func (store mockStore) Delete(key []byte) {
	store.db.Delete(key, &writeAsync)
}

func Mock() Interface {
	dir, err := ioutil.TempDir(os.TempDir(), "rocksdb")
	if err != nil {
		panic(err)
	}
	db := newDB(dir)
	return mockStore{db}
}
