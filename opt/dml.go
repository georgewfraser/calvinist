package opt

import (
	"fmt"
	"hash"
	"reflect"
	"strings"
)

type DML interface {
	dmlNode()
	String() string
}

type (
	CreateDatabase struct {
		Name []string
	}
	CreateTable struct {
		Name                   []string
		Columns                []ColumnDefinition
		PrimaryKey             []int
		ForeignKeys            []ForeignKeyConstraint
		PartitionBy, ClusterBy []int
		ReplaceIfNotExists     bool
	}
	CreateIndex struct {
		Name    []string
		Unique  bool
		Columns []Index
	}
	AlterTable struct {
		Name                 []string
		Actions              []AlterAction
		DoNothingIfNotExists bool
	}
	Drop struct {
		ObjectType           ObjectType
		Name                 []string
		DoNothingIfNotExists bool
	}
	Rename struct {
		ObjectType ObjectType
		From, To   []string
	}
)

func (CreateDatabase) dmlNode() {}
func (CreateTable) dmlNode()    {}
func (CreateIndex) dmlNode()    {}
func (AlterTable) dmlNode()     {}
func (Drop) dmlNode()           {}
func (Rename) dmlNode()         {}

func (op CreateDatabase) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.Name, "."))
	return s.String()
}
func (op CreateTable) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.Name, "."))
	for _, c := range op.Columns {
		s.WriteString(" (")
		s.WriteString(c.String())
		s.WriteRune(')')
	}
	if op.PrimaryKey != nil {
		s.WriteString(" (PrimaryKey")
		for _, c := range op.PrimaryKey {
			s.WriteString(fmt.Sprintf(" %d", c))
		}
		s.WriteString(")")
	}
	if op.ForeignKeys != nil {
		s.WriteString(" (ForeignKey [")
		for _, fk := range op.ForeignKeys {
			for i, c := range fk.From {
				s.WriteString(fmt.Sprintf("%d", c))
				if i < len(fk.From)-1 {
					s.WriteRune(' ')
				}
			}
			s.WriteString("] ")
			s.WriteString(fk.Table)
			s.WriteString(" [")
			for i, c := range fk.To {
				s.WriteString(fmt.Sprintf("%d", c))
				if i < len(fk.To)-1 {
					s.WriteRune(' ')
				}
			}
			s.WriteString("])")
		}
		s.WriteRune(')')
	}
	if op.PartitionBy != nil {
		s.WriteString(" (PartitionBy")
		for _, c := range op.PartitionBy {
			s.WriteString(fmt.Sprintf(" %d", c))
		}
		s.WriteRune(')')
	}
	if op.ClusterBy != nil {
		s.WriteString(" (ClusterBy")
		for _, c := range op.ClusterBy {
			s.WriteString(fmt.Sprintf(" %d", c))
		}
		s.WriteRune(')')
	}
	if op.ReplaceIfNotExists {
		s.WriteString(" OrReplace")
	}
	return s.String()
}
func (op CreateIndex) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.Name, "."))
	for _, c := range op.Columns {
		s.WriteRune(' ')
		s.WriteRune('(')
		s.WriteString(c.Name)
		if c.Descending {
			s.WriteString(" Desc")
		}
		s.WriteRune(')')
	}
	if op.Unique {
		s.WriteString(" Unique")
	}
	return s.String()
}
func (op AlterTable) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.Name, "."))
	if op.DoNothingIfNotExists {
		s.WriteString(" IfExists")
	}
	for _, action := range op.Actions {
		s.WriteString(" (")
		s.WriteString(action.String())
		s.WriteRune(')')
	}
	return s.String()
}
func (op Drop) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.Name, "."))
	if op.DoNothingIfNotExists {
		s.WriteString(" IfExists")
	}
	return s.String()
}
func (op Rename) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.ObjectType.String())
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.From, "."))
	s.WriteRune(' ')
	s.WriteString(strings.Join(op.To, "."))
	return s.String()
}

func equalDML(left, right DML) bool {
	// I think we can get away with this because there's no pointers
	return reflect.DeepEqual(left, right)
}

func hashDML(op DML, h hash.Hash32) {
	// I think we can get away with this because there's no pointers
	string := fmt.Sprintf("%#v", op)
	h.Write([]byte(string))
}

type Index struct {
	Name       string
	Descending bool
}

type ColumnDefinition struct {
	Name    string
	Type    reflect.Type
	NotNull bool
	Default ScalarExpr
}

func (c ColumnDefinition) String() string {
	var s strings.Builder
	s.WriteString(c.Name)
	s.WriteRune(' ')
	s.WriteString(c.Type.Name())
	if c.NotNull {
		s.WriteString(" NotNull")
	}
	if c.Default != nil {
		s.WriteString(" (Default ")
		s.WriteString(c.Default.String())
		s.WriteRune(')')
	}
	return s.String()
}

type ForeignKeyConstraint struct {
	Name     string
	From     []int
	Table    string
	To       []int
	Enforced bool
}

type ObjectType int

const (
	ObjectTypeDatabase ObjectType = iota
	ObjectTypeTable
	ObjectTypeIndex
	ObjectTypeColumn
)

func (op ObjectType) String() string {
	switch op {
	case ObjectTypeDatabase:
		return "ObjectTypeDatabase"
	case ObjectTypeTable:
		return "ObjectTypeTable"
	case ObjectTypeIndex:
		return "ObjectTypeIndex"
	case ObjectTypeColumn:
		return "ObjectTypeColumn"
	default:
		panic(op)
	}
}

type AlterAction interface {
	alterNode()
	String() string
}

type (
	AddColumn struct {
		Column               ColumnDefinition
		DoNothingIfNotExists bool
	}
	DropColumn struct {
		Column               string
		DoNothingIfNotExists bool
	}
)

func (AddColumn) alterNode()  {}
func (DropColumn) alterNode() {}

func (op AddColumn) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Column.String())
	if op.DoNothingIfNotExists {
		s.WriteString(" IfExists")
	}
	return s.String()
}
func (op DropColumn) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Column)
	if op.DoNothingIfNotExists {
		s.WriteString(" IfExists")
	}
	return s.String()
}

func equalName(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return false
}
