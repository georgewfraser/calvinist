package storage

import "github.com/cockroachdb/pebble"

func Scan(store *pebble.DB, table int32, from, until []byte) *pebble.Iterator {
	fromKey := Key{
		Table: table,
		Key:   from,
	}
	untilKey := Key{
		Table: table,
		Key:   until,
	}
	return store.NewIter(&pebble.IterOptions{
		LowerBound: fromKey.Encode(),
		UpperBound: untilKey.Encode(),
	})
}

func Get(store *pebble.DB, key Key) Row {
	bytes, err := store.Get(key.Encode())
	if err == pebble.ErrNotFound {
		panic(key.Format() + " not found")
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

func Put(store *pebble.DB, row Row) {
	store.Set(row.Key.Encode(), row.Value.Encode(), &writeAsync)
}
