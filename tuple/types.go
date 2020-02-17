package tuple

import (
	"math/big"
	"reflect"
	"strings"
	"time"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Type struct {
	Kind Kind
	// Array is present when Type == ARRAY.
	Array *Type
	// Struct is present when Type == STRUCT.
	Struct []Type
}

func (c Type) ZetaType(name Name) *zetasql.TypeProto {
	kind := c.Kind.ZetaKind()
	return &zetasql.TypeProto{
		TypeKind: &kind,
		// TODO arrays and structs needs additional info
	}
}

func (c Type) String() string {
	switch c.Kind {
	case STRUCT:
		fields := make([]string, len(c.Struct))
		for i, f := range c.Struct {
			fields[i] = f.String()
		}
		return "STRUCT<" + strings.Join(fields, ", ") + ">"
	case ARRAY:
		return "ARRAY<" + c.Array.String() + ">"
	default:
		return c.Kind.String()
	}
}

func (c Type) Equal(d Type) bool {
	if c.Kind != d.Kind {
		return false
	}
	switch c.Kind {
	case STRUCT:
		if len(c.Struct) != len(d.Struct) {
			return false
		}
		for i := range c.Struct {
			if !c.Struct[i].Equal(d.Struct[i]) {
				return false
			}
		}
		return true
	case ARRAY:
		return c.Array.Equal(*d.Array)
	default:
		return true
	}
}

type Kind int

const (
	UNKNOWN Kind = iota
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

func (t Kind) Reflect() reflect.Type {
	switch Kind(t) {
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

func (t Kind) String() string {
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

func (t Kind) Name() string {
	return t.Reflect().String()
}

func (t Kind) ZetaKind() zetasql.TypeKind {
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
