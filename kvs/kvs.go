package kvs

import (
	"time"

	"github.com/Azure/golua/lua"
)

// Row contains one version of a row in a key-value store.
type Row struct {
	Key      lua.Value
	Modified int64
	Value    lua.Value
}

// Table is an interface to a single table of a multiversion key-value store.
type Table interface {
	Get(key lua.Value, version int64) Row
	Range(fromKey, untilKey lua.Value, version int64) []Row
	Put(key, value lua.Value, version int64)
	PutAsync(key, value lua.Value, version int64)
	Delete(key lua.Value, version int64)
	Expire(key lua.Value, version int64, when time.Time)
}
