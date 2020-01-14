package opt

import (
	"math/big"
	"reflect"
	"time"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Type int

const (
	INT64 Type = iota
	BOOL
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
	case INT64:
		return reflect.TypeOf(int64(0))
	case BOOL:
		return reflect.TypeOf(false)
	case DOUBLE:
		return reflect.TypeOf(float64(0))
	case STRING:
		return reflect.TypeOf("")
	case BYTES:
		return reflect.TypeOf([]byte(""))
	case DATE:
		return reflect.TypeOf(time.Unix(0, 0))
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
		return reflect.TypeOf(new(big.Int))
	default:
		panic(t)
	}
}

func (t Type) String() string {
	switch t {
	case INT64:
		return "INT64"
	case BOOL:
		return "BOOL"
	case DOUBLE:
		return "DOUBLE"
	case STRING:
		return "STRING"
	case BYTES:
		return "BYTES"
	case DATE:
		return "DATE"
	case TIMESTAMP:
		return "TIMESTAMP"
	case ENUM:
		return "ENUM"
	case ARRAY:
		return "ARRAY"
	case STRUCT:
		return "STRUCT"
	case PROTO:
		return "PROTO"
	case TIME:
		return "TIME"
	case DATETIME:
		return "DATETIME"
	case GEOGRAPHY:
		return "GEOGRAPHY"
	case NUMERIC:
		return "NUMERIC"
	default:
		panic(int(t))
	}
}

func (t Type) Name() string {
	return t.Reflect().String()
}

func TypeOf(t *zetasql.TypeProto) Type {
	switch *t.TypeKind {
	case zetasql.TypeKind_TYPE_INT64:
		return INT64
	case zetasql.TypeKind_TYPE_BOOL:
		return BOOL
	case zetasql.TypeKind_TYPE_DOUBLE:
		return DOUBLE
	case zetasql.TypeKind_TYPE_STRING:
		return STRING
	case zetasql.TypeKind_TYPE_BYTES:
		return BYTES
	case zetasql.TypeKind_TYPE_DATE:
		return DATE
	case zetasql.TypeKind_TYPE_TIMESTAMP:
		return TIMESTAMP
	case zetasql.TypeKind_TYPE_ENUM:
		return ENUM
	case zetasql.TypeKind_TYPE_ARRAY:
		panic("TODO")
	case zetasql.TypeKind_TYPE_STRUCT:
		panic("TODO")
	case zetasql.TypeKind_TYPE_PROTO:
		panic("TODO")
	case zetasql.TypeKind_TYPE_TIME:
		return TIME
	case zetasql.TypeKind_TYPE_DATETIME:
		return DATETIME
	case zetasql.TypeKind_TYPE_GEOGRAPHY:
		panic("TODO")
	case zetasql.TypeKind_TYPE_NUMERIC:
		return NUMERIC
	default:
		panic(t.TypeKind)
	}
}
