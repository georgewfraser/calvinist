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
		if row.Table == table && storage.LessEq(since, row.Key.Key) && storage.Less(row.Key.Key, until) {
			acc = append(acc, row)
		}
	}
	return acc
}
