package opt

import (
	"fmt"
	"hash"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type ScalarExprType int

const (
	LiteralType ScalarExprType = iota
	ColumnType
	CallFnType
	CallAggregateFnType
)

type ScalarExpr interface {
	exprNode()
	Hash(hash.Hash32)
	Equal(ScalarExpr) bool
	String() string
}

type Literal struct {
	Value interface{}
}

type Column struct {
	Column *zetasql.ResolvedColumnProto
}

type CallFn struct {
	Fn   *zetasql.FunctionRefProto
	Args []ScalarExpr
}

type CallAggregateFn struct {
	Fn   *zetasql.FunctionRefProto
	Args []ScalarExpr
	// TODO distinct, having {max/min}, order by, limit
}

func (Literal) exprNode()         {}
func (Column) exprNode()          {}
func (CallFn) exprNode()          {}
func (CallAggregateFn) exprNode() {}

func (e Literal) Hash(h hash.Hash32)         {}
func (e Column) Hash(h hash.Hash32)          {}
func (e CallFn) Hash(h hash.Hash32)          {}
func (e CallAggregateFn) Hash(h hash.Hash32) {}

func (left Literal) Equal(right ScalarExpr) bool {
	if right, ok := right.(Literal); ok {
		return reflect.DeepEqual(left.Value, right.Value)
	}
	return false
}
func (left Column) Equal(right ScalarExpr) bool {
	if right, ok := right.(Column); ok {
		return *left.Column.ColumnId == *right.Column.ColumnId
	}
	return false
}
func (left CallFn) Equal(right ScalarExpr) bool {
	if right, ok := right.(CallFn); ok {
		if *left.Fn.Name != *right.Fn.Name {
			return false
		}
		for i := range left.Args {
			if !left.Args[i].Equal(right.Args[i]) {
				return false
			}
		}
		return true
	}
	return false
}
func (left CallAggregateFn) Equal(right ScalarExpr) bool {
	if right, ok := right.(CallAggregateFn); ok {
		if *left.Fn.Name != *right.Fn.Name {
			return false
		}
		for i := range left.Args {
			if !left.Args[i].Equal(right.Args[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (e Literal) String() string { return fmt.Sprintf("%#v", e.Value) }
func (e Column) String() string  { return fmt.Sprintf("%s.%s", *e.Column.TableName, *e.Column.Name) }
func (e CallFn) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(*e.Fn.Name)
	for _, a := range e.Args {
		s.WriteRune(' ')
		s.WriteString(a.String())
	}
	s.WriteRune(')')
	return s.String()
}
func (e CallAggregateFn) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(*e.Fn.Name)
	for _, a := range e.Args {
		s.WriteRune(' ')
		s.WriteString(a.String())
	}
	s.WriteRune(')')
	return s.String()
}
