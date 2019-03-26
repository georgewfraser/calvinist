package kvs

import (
	"time"

	"github.com/Azure/golua/lua"
)

type Row struct {
	Key      lua.Value
	Modified int64
	Value    lua.Value
}

type Table interface {
	Get(key lua.Value, version int64) Row
	Scan(fromKey, untilKey lua.Value, version int64) []Row
	Put(key, value lua.Value, version int64)
	PutAsync(key, value lua.Value, version int64)
	Delete(key lua.Value, version int64)
	Expire(key lua.Value, version int64, when time.Time)
}
