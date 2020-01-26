package store

import (
	"io/ioutil"
	"os"

	"github.com/cockroachdb/pebble"
)

type local struct {
	db *pebble.DB
}

func (store local) Get(key []byte) ([]byte, error) {
	return store.db.Get(key)
}
func (store local) Set(key, value []byte) error {
	return store.db.Set(key, value, &writeAsync)
}
func (store local) NewIter(o *pebble.IterOptions) *pebble.Iterator {
	return store.db.NewIter(o)
}
func (store local) Delete(key []byte) error {
	return store.db.Delete(key, &writeAsync)
}
func (store local) Flush() error {
	return store.db.Flush()
}
func (store local) Close() error {
	return store.db.Close()
}

func Open(dir string) Interface {
	db := newDB(dir)
	return local{db}
}

func Mock() Interface {
	dir, err := ioutil.TempDir(os.TempDir(), "rocksdb")
	if err != nil {
		panic(err)
	}
	return Open(dir)
}
