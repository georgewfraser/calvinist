package opt

import (
	"math/big"
	"reflect"
	"time"
)

type Type int

const (
	INT32 Type = iota
	INT64
	UINT32
	UINT64
	BOOL
	FLOAT
	DOUBLE
	STRING
	BYTES
	DATE
	TIMESTAMP
	ENUM
	ARRAY
	STRUCT
	PROTO
	TIME
	DATETIME
	GEOGRAPHY
	NUMERIC
)

func (t Type) Reflect() reflect.Type {
	switch Type(t) {
	case INT32:
		return reflect.TypeOf(int32(0))
	case INT64:
		return reflect.TypeOf(int64(0))
	case UINT32:
		return reflect.TypeOf(uint32(0))
	case UINT64:
		return reflect.TypeOf(uint64(0))
	case BOOL:
		return reflect.TypeOf(false)
	case FLOAT:
		return reflect.TypeOf(float32(0))
	case DOUBLE:
		return reflect.TypeOf(float64(0))
	case STRING:
		return reflect.TypeOf("")
	case BYTES:
		return reflect.TypeOf([]byte(""))
	case DATE:
		panic("TODO")
	case TIMESTAMP:
		return reflect.TypeOf(time.Unix(0, 0))
	case ENUM:
		return reflect.TypeOf(int32(0))
	case ARRAY:
		panic("TODO")
	case STRUCT:
		panic("TODO")
	case PROTO:
		panic("TODO")
	case TIME:
		panic("TODO")
	case DATETIME:
		panic("TODO")
	case GEOGRAPHY:
		panic("TODO")
	case NUMERIC:
		return reflect.TypeOf(big.NewFloat(0))
	default:
		panic(t)
	}
}

func (t Type) String() string {
	return t.Reflect().String()
}
