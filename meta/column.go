package meta

import "strings"

type Column struct {
	Name    string
	Type    Type
	NotNull bool
}

func (c Column) String() string {
	var s strings.Builder
	s.WriteString(c.Name)
	s.WriteRune(' ')
	s.WriteString(c.Type.String())
	if c.NotNull {
		s.WriteString(" NotNull")
	}
	return s.String()
}
