package meta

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
		return reflect.TypeOf(new(interface{}))
	case STRUCT:
		return reflect.TypeOf(new(interface{}))
	case PROTO:
		return reflect.TypeOf(new(interface{}))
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
		return ARRAY
	case zetasql.TypeKind_TYPE_STRUCT:
		return STRUCT
	case zetasql.TypeKind_TYPE_PROTO:
		return PROTO
	case zetasql.TypeKind_TYPE_NUMERIC:
		return NUMERIC
	default:
		panic(t.TypeKind)
	}
}

func (t Type) ZetaKind() zetasql.TypeKind {
	switch t {
	case INT64:
		return zetasql.TypeKind_TYPE_INT64
	case BOOL:
		return zetasql.TypeKind_TYPE_BOOL
	case DOUBLE:
		return zetasql.TypeKind_TYPE_DOUBLE
	case STRING:
		return zetasql.TypeKind_TYPE_STRING
	case BYTES:
		return zetasql.TypeKind_TYPE_BYTES
	case DATE:
		return zetasql.TypeKind_TYPE_DATE
	case TIMESTAMP:
		return zetasql.TypeKind_TYPE_TIMESTAMP
	case ENUM:
		return zetasql.TypeKind_TYPE_ENUM
	case ARRAY:
		return zetasql.TypeKind_TYPE_ARRAY
	case STRUCT:
		return zetasql.TypeKind_TYPE_STRUCT
	case PROTO:
		return zetasql.TypeKind_TYPE_PROTO
	case NUMERIC:
		return zetasql.TypeKind_TYPE_NUMERIC
	default:
		panic(t)
	}
}

func (t Type) ZetaType() *zetasql.TypeProto {
	kind := t.ZetaKind()
	return &zetasql.TypeProto{
		TypeKind: &kind,
		// TODO arrays and structs needs additional info
	}
}
