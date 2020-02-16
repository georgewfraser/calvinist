package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math/big"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zetasql"
)

type ScalarExpr interface {
	exprNode()
	Type() tuple.Column
	used() Schema
	correlated(inputs []Schema) bool
	hash(hash.Hash32)
	equal(ScalarExpr) bool
	String() string
}

type Literal struct {
	Value interface{}
	As    tuple.Column
}

type Column struct {
	Column *zetasql.ResolvedColumnProto
}

type Call struct {
	Function Function
	Args     []ScalarExpr
	Types    []tuple.Column
	Returns  tuple.Column
}

type Cast struct {
	Value    ScalarExpr
	From, To tuple.Column
}

func (Literal) exprNode() {}
func (Column) exprNode()  {}
func (Call) exprNode()    {}
func (Cast) exprNode()    {}

func (e Literal) Type() tuple.Column { return e.As }
func (e Column) Type() tuple.Column  { return TypeOf(e.Column.Type) }
func (e Call) Type() tuple.Column    { return e.Returns }
func (e Cast) Type() tuple.Column    { return e.To }

func (e Literal) used() Schema {
	return emptySchema
}
func (e Column) used() Schema {
	return makeSchema(e.Column)
}
func (e Call) used() Schema {
	return unionSchema(e.Args)
}
func (e Cast) used() Schema {
	return e.Value.used()
}

func (e Literal) correlated(inputs []Schema) bool {
	return false
}
func (e Column) correlated(inputs []Schema) bool {
	for _, schema := range inputs {
		if schema.Contains(e.Column) {
			return false
		}
	}
	return true
}
func (e Call) correlated(inputs []Schema) bool {
	for _, a := range e.Args {
		if a.correlated(inputs) {
			return true
		}
	}
	return false
}
func (e Cast) correlated(inputs []Schema) bool {
	return e.Value.correlated(inputs)
}

func (e Literal) hash(h hash.Hash32) {
	h.Write([]byte(fmt.Sprintf("%v", e.Value)))
	h.Write([]byte(fmt.Sprintf("%v", e.As)))
}
func (e Column) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *e.Column.ColumnId)
}
func (e Call) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, e.Function)
	for _, a := range e.Args {
		a.hash(h)
	}
}
func (e Cast) hash(h hash.Hash32) {
	e.Value.hash(h)
	h.Write([]byte(fmt.Sprintf("%v", e.To)))
}

func (e Literal) equal(that ScalarExpr) bool {
	if that, ok := that.(Literal); ok {
		return reflect.DeepEqual(e.Value, that.Value) && reflect.DeepEqual(e.As, that.As)
	}
	return false
}
func (e Column) equal(that ScalarExpr) bool {
	if that, ok := that.(Column); ok {
		return *e.Column.ColumnId == *that.Column.ColumnId
	}
	return false
}
func (e Call) equal(that ScalarExpr) bool {
	if that, ok := that.(Call); ok {
		if e.Function != that.Function {
			return false
		}
		if len(e.Args) != len(that.Args) {
			return false
		}
		for i := range e.Args {
			if !e.Args[i].equal(that.Args[i]) {
				return false
			}
		}
		return true
	}
	return false
}
func (e Cast) equal(that ScalarExpr) bool {
	if that, ok := that.(Cast); ok {
		return e.Value.equal(that.Value) && e.From.Equal(that.From) && e.To.Equal(that.To)
	}
	return false
}

func (e Literal) String() string {
	switch e.As.Type {
	case tuple.NUMERIC:
		i := e.Value.(*big.Int)
		f := new(big.Float).SetInt(i)
		f.Quo(f, big.NewFloat(1e9))
		return f.String()
	default:
		return fmt.Sprintf("%#v", e.Value)
	}
}
func (e Column) String() string {
	if verboseTables {
		return fmt.Sprintf("%s.%s~%d", *e.Column.TableName, *e.Column.Name, *e.Column.ColumnId)
	}
	return fmt.Sprintf("%s.%s", *e.Column.TableName, *e.Column.Name)
}
func (e Call) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(e.Function.Name())
	for _, a := range e.Args {
		s.WriteRune(' ')
		s.WriteString(a.String())
	}
	s.WriteRune(')')
	return s.String()
}
func (e Cast) String() string {
	var s strings.Builder
	s.WriteString("(Cast ")
	s.WriteString(e.Value.String())
	s.WriteRune(' ')
	s.WriteString(e.To.String())
	s.WriteRune(')')
	return s.String()
}

func unionSchema(exprs []ScalarExpr) Schema {
	union := make(Schema)
	for _, e := range exprs {
		union.Merge(e.used())
	}
	return union
}
