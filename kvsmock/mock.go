package kvsmock

import (
	"bytes"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/google/btree"
)

type row struct {
	key     []byte
	version uint64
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
	rows    *btree.BTree
	version uint64
}

func (t *table) Get(key []byte, version uint64) ([]byte, uint64) {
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
	return last.value, last.version
}

func (t *table) Tail(fromKey []byte, version uint64) []kvs.Row {
	current := row{
		key:     fromKey,
		version: 0,
		value:   nil,
	}
	filter := []kvs.Row{}
	emit := func(newKey []byte) {
		if current.value != nil {
			filter = append(filter, kvs.Row{
				Key:   current.key,
				Value: current.value,
			})
		}
		current.key = newKey
		current.value = nil
	}
	t.rows.AscendGreaterOrEqual(row{key: fromKey, version: 0}, func(i btree.Item) bool {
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

func (t *table) Put(key, value []byte) uint64 {
	t.rows.ReplaceOrInsert(row{
		key:     key,
		version: t.version,
		value:   value,
	})
	t.version++
	return t.version - 1
}

func (t *table) Delete(key []byte) uint64 {
	return t.Put(key, nil)
}

type store map[string]*table

func (s store) Table(namespace, collection string) kvs.Table {
	key := namespace + "." + collection
	if s[key] == nil {
		s[key] = &table{rows: btree.New(2), version: 1}
	}
	return s[key]
}

func Mem() kvs.Store {
	return store(map[string]*table{})
}
