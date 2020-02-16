package tuple

import (
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Schema []Column

type Column struct {
	Type Type
	// Array is present when Type == ARRAY.
	Array *Column
	// Struct is present when Type == STRUCT.
	Struct Schema
}

func (c Column) ZetaType(name Name) *zetasql.TypeProto {
	kind := c.Type.ZetaKind()
	return &zetasql.TypeProto{
		TypeKind: &kind,
		// TODO arrays and structs needs additional info
	}
}

func (c Column) String() string {
	switch c.Type {
	case STRUCT:
		fields := make([]string, len(c.Struct))
		for i, f := range c.Struct {
			fields[i] = f.String()
		}
		return "STRUCT<" + strings.Join(fields, ", ") + ">"
	case ARRAY:
		return "ARRAY<" + c.Array.String() + ">"
	default:
		return c.Type.String()
	}
}

func (c Column) Equal(d Column) bool {
	if c.Type != d.Type {
		return false
	}
	switch c.Type {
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
