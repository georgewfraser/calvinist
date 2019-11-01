package scheduler

import (
	"bytes"

	"github.com/georgewfraser/hobbes/storage"
)

type cachedReads []storage.Row

func (rows cachedReads) Get(key storage.Key) storage.Row {
	for _, row := range rows {
		if row.Table == key.Table && bytes.Equal(row.Key.Key, key.Key) {
			return row
		}
	}
	return storage.NotFound
}
func (rows cachedReads) Scan(from, until storage.Key) []storage.Row {
	var acc []storage.Row
	for _, row := range rows {
		if row.Table == from.Table && bytes.Compare(from.Key, row.Key.Key) <= 0 && bytes.Compare(row.Key.Key, until.Key) < 0 {
			acc = append(acc, row)
		}
	}
	return acc
}
