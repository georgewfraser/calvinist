package mocks

import (
	"bytes"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/google/btree"
)

type row struct {
	key     []byte
	version int64
	value   []byte
}

func (r row) Less(s btree.Item) bool {
	switch bytes.Compare(r.key, s.(row).key) {
	case -1:
		return true
	case 0:
		return r.version < s.(row).version
	default:
		return false
	}
}

type table struct {
	rows *btree.BTree
}

func (t *table) Get(key []byte, version int64) kvs.Row {
	var last row
	t.rows.AscendGreaterOrEqual(row{key: key, version: 0}, func(i btree.Item) bool {
		if !bytes.Equal(i.(row).key, key) {
			return false
		}
		if i.(row).version <= version {
			last = i.(row)
		}
		return true
	})
	return kvs.Row{
		Key:      last.key,
		Modified: last.version,
		Value:    last.value,
	}
}

func (t *table) Scan(fromKey, untilKey []byte, version int64) []kvs.Row {
	current := row{
		key:     fromKey,
		version: 0,
		value:   nil,
	}
	filter := []kvs.Row{}
	emit := func(newKey []byte) {
		if current.value != nil {
			filter = append(filter, kvs.Row{
				Key:      current.key,
				Modified: current.version,
				Value:    current.value,
			})
		}
		current.key = newKey
		current.value = nil
	}
	t.rows.AscendRange(row{key: fromKey, version: 0}, row{key: untilKey, version: 0}, func(i btree.Item) bool {
		// Encountered new key
		if !bytes.Equal(i.(row).key, current.key) {
			emit(i.(row).key)
		}
		if i.(row).version <= version {
			current = i.(row)
		}
		return true
	})
	emit(nil)
	return filter
}

func (t *table) Put(key, value []byte, version int64) {
	t.rows.ReplaceOrInsert(row{
		key:     key,
		version: version,
		value:   value,
	})
}

func (t *table) PutAsync(key, value []byte, version int64) {
	t.Put(key, value, version)
}

func (t *table) Delete(key []byte, version int64) {
	t.Put(key, nil, version)
}

func (t *table) Expire(key []byte, version int64, time time.Time) {
	// Nothing to do
}

// Kvs creates an in-memory mock implementation of `kvs.Table`.
func Kvs() kvs.Table {
	return &table{
		rows: btree.New(2),
	}
}
