package opt

import (
	"fmt"
	"hash"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/tuple"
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
		Name                               []string
		Names                              []tuple.Name
		Schema                             []tuple.Type
		PrimaryKey, PartitionBy, ClusterBy []int
		ReplaceIfNotExists                 bool
	}
	CreateIndex struct {
		IndexName []string
		Unique    bool
		TableName []string
		Columns   []Index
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
	for i := range op.Names {
		s.WriteString(" (")
		s.WriteString(op.Names[i].Name)
		s.WriteRune(' ')
		s.WriteString(op.Schema[i].Kind.String())
		s.WriteRune(')')
	}
	if op.PrimaryKey != nil {
		s.WriteString(" (PrimaryKey")
		for _, c := range op.PrimaryKey {
			s.WriteString(fmt.Sprintf(" %d", c))
		}
		s.WriteString(")")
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
	s.WriteString(strings.Join(op.IndexName, "."))
	for _, c := range op.Columns {
		s.WriteRune(' ')
		s.WriteString(strings.Join(op.TableName, "."))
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
		Name                 tuple.Name
		Type                 tuple.Type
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
	s.WriteString(op.Name.String(op.Type))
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
