package tuple

import "strings"

type Name struct {
	Name   string
	Array  *Name
	Struct []Name
}

func (name Name) String(schema Type) string {
	if name.Array != nil {
		return name.Name + " ARRAY<" + name.Array.String(*schema.Array) + ">"
	}
	if name.Struct != nil {
		members := make([]string, len(name.Struct))
		for i := range name.Struct {
			members[i] = name.Struct[i].String(schema.Struct[i])
		}
		return name.Name + "STRUCT<" + strings.Join(members, ", ") + ">"
	}
	return name.Name + " " + schema.Kind.String()
}
