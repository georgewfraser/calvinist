package mocks

import (
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/txns"
	"github.com/google/btree"
)

type row struct {
	key     lua.Value
	version int64
	value   lua.Value
}

func (r row) Less(s btree.Item) bool {
	return txns.Less(r.key, s.(row).key)
}

// TODO rename store
type table struct {
	tables map[string]*btree.BTree
}

func (t *table) table(name string) *btree.BTree {
	if t.tables[name] == nil {
		t.tables[name] = btree.New(2)
	}
	return t.tables[name]
}

func (t *table) Get(table string, key lua.Value, version int64) kvs.Row {
	var last row
	t.table(table).AscendGreaterOrEqual(row{key: key, version: 0}, func(i btree.Item) bool {
		if i.(row).key != key {
			return false
		}
		if i.(row).version <= version {
			last = i.(row)
		}
		return true
	})
	return kvs.Row{
		Table:    table,
		Key:      last.key,
		Modified: last.version,
		Value:    last.value,
	}
}

func (t *table) Range(table string, fromKey, untilKey lua.Value, version int64) []kvs.Row {
	current := row{
		key:     fromKey,
		version: 0,
		value:   nil,
	}
	filter := []kvs.Row{}
	emit := func(newKey lua.Value) {
		if current.value != nil {
			filter = append(filter, kvs.Row{
				Table:    table,
				Key:      current.key,
				Modified: current.version,
				Value:    current.value,
			})
		}
		current.key = newKey
		current.value = nil
	}
	t.table(table).AscendRange(row{key: fromKey, version: 0}, row{key: untilKey, version: 0}, func(i btree.Item) bool {
		// Encountered new key
		if i.(row).key != current.key {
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

func (t *table) Put(table string, key, value lua.Value, version int64) {
	t.table(table).ReplaceOrInsert(row{
		key:     key,
		version: version,
		value:   value,
	})
}

func (t *table) PutAsync(table string, key, value lua.Value, version int64) {
	t.Put(table, key, value, version)
}

func (t *table) Delete(table string, key lua.Value, version int64) {
	t.Put(table, key, nil, version)
}

func (t *table) Expire(table string, key lua.Value, version int64, time time.Time) {
	// Nothing to do
}

// Kvs creates an in-memory mock implementation of `kvs.Table`.
func Kvs() kvs.Table {
	return &table{
		tables: map[string]*btree.BTree{},
	}
}
