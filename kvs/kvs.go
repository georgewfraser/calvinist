package kvs

import (
	"time"

	"github.com/Azure/golua/lua"
)

// Row contains one version of a row in a key-value store.
type Row struct {
	Table    string
	Key      lua.Value
	Modified int64
	Value    lua.Value
}

// TODO rename Store
// Table is an interface to a single table of a multiversion key-value store.
type Table interface {
	Get(table string, key lua.Value, version int64) Row
	Range(table string, fromKey, untilKey lua.Value, version int64) []Row
	Put(table string, key, value lua.Value, version int64)
	PutAsync(table string, key, value lua.Value, version int64)
	Delete(table string, key lua.Value, version int64)
	Expire(table string, key lua.Value, version int64, when time.Time)
}
