package tuple

import (
	"math/big"
	"reflect"
	"time"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Type int

const (
	UNKNOWN Type = iota
	BOOL
	INT64
	DOUBLE
	STRING
	BYTES
	DATE
	TIMESTAMP
	ENUM
	NUMERIC
	STRUCT
	ARRAY
)

func (t Type) Reflect() reflect.Type {
	switch Type(t) {
	case UNKNOWN:
		return nil
	case BOOL:
		return reflect.TypeOf(false)
	case INT64:
		return reflect.TypeOf(int64(0))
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
	case NUMERIC:
		return reflect.TypeOf(new(big.Int))
	case STRUCT:
		return reflect.TypeOf(new(interface{}))
	case ARRAY:
		return reflect.TypeOf(new(interface{}))
	default:
		panic(t)
	}
}

func (t Type) String() string {
	switch t {
	case UNKNOWN:
		return "UNKNOWN"
	case BOOL:
		return "BOOL"
	case INT64:
		return "INT64"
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
	case NUMERIC:
		return "NUMERIC"
	case STRUCT:
		return "STRUCT"
	case ARRAY:
		return "ARRAY"
	default:
		panic(int(t))
	}
}

func (t Type) Name() string {
	return t.Reflect().String()
}

func (t Type) ZetaKind() zetasql.TypeKind {
	switch t {
	case BOOL:
		return zetasql.TypeKind_TYPE_BOOL
	case INT64:
		return zetasql.TypeKind_TYPE_INT64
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
	case NUMERIC:
		return zetasql.TypeKind_TYPE_NUMERIC
	case STRUCT:
		return zetasql.TypeKind_TYPE_STRUCT
	case ARRAY:
		return zetasql.TypeKind_TYPE_ARRAY
	default:
		panic(t)
	}
}
