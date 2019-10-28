package scheduler

import (
	"bytes"

	"github.com/georgewfraser/hobbes/storage"
)

type cachedReads []storage.Row

func (rows cachedReads) Get(table int32, key []byte) []byte {
	for _, row := range rows {
		if row.Table == table && bytes.Equal(row.Key.Key, key) {
			return row.Value.Value
		}
	}
	return nil
}
func (rows cachedReads) Range(table int32, since, until []byte) []storage.Row {
	var acc []storage.Row
	for _, row := range rows {
		if row.Table == table && bytes.Compare(since, row.Key.Key) <= 0 && bytes.Compare(row.Key.Key, until) < 0 {
			acc = append(acc, row)
		}
	}
	return acc
}
