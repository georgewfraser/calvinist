package tuple

import "strings"

type Names []Name

func (names Names) String(schema Schema) string {
	ss := make([]string, len(names))
	for i := range names {
		ss[i] = names[i].String(schema[i])
	}
	return strings.Join(ss, ", ")
}

type Name struct {
	Name   string
	Array  *Name
	Struct Names
}

func (name Name) String(column Column) string {
	if name.Array != nil {
		return name.Name + " ARRAY<" + name.Array.String(*column.Array) + ">"
	}
	if name.Struct != nil {
		return name.Name + "STRUCT<" + name.Struct.String(column.Struct) + ">"
	}
	return name.Name + " " + column.Type.String()
}
