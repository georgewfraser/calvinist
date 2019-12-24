package opt

import (
	"encoding/binary"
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

type Subquery struct {
	Type       SubqueryType
	In         ScalarExpr
	Parameters []*zetasql.ResolvedColumnRefProto
	Query      OperatorExpr
}

type SubqueryType int

const (
	SubqueryScalar SubqueryType = iota
	SubqueryExists
	SubqueryIn
	SubqueryArray
)

func (Literal) exprNode()         {}
func (Column) exprNode()          {}
func (CallFn) exprNode()          {}
func (CallAggregateFn) exprNode() {}
func (Subquery) exprNode()        {}

func (e Literal) Hash(h hash.Hash32) {
	h.Write([]byte(fmt.Sprintf("%v", e.Value)))
}
func (e Column) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *e.Column.ColumnId)
}
func (e CallFn) Hash(h hash.Hash32) {
	h.Write([]byte(*e.Fn.Name))
	for _, a := range e.Args {
		a.Hash(h)
	}
}
func (e CallAggregateFn) Hash(h hash.Hash32) {
	h.Write([]byte(*e.Fn.Name))
	for _, a := range e.Args {
		a.Hash(h)
	}
}
func (e Subquery) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, int(e.Type))
	if e.In != nil {
		e.In.Hash(h)
	}
	for _, p := range e.Parameters {
		binary.Write(h, binary.LittleEndian, *p.Column.ColumnId)
	}
	e.Query.Hash(h)
}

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
		if len(left.Args) != len(right.Args) {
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
		if len(left.Args) != len(right.Args) {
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
func (left Subquery) Equal(right ScalarExpr) bool {
	if right, ok := right.(Subquery); ok {
		if left.Type != right.Type {
			return false
		}
		if !equalExpr(left.In, right.In) {
			return false
		}
		if len(left.Parameters) != len(right.Parameters) {
			return false
		}
		for i := range left.Parameters {
			if *left.Parameters[i].Column.ColumnId != *right.Parameters[i].Column.ColumnId {
				return false
			}
		}
		if !left.Query.Equal(right.Query) {
			return false
		}
		return true
	}
	return false
}
func equalExpr(left, right ScalarExpr) bool {
	if left == nil || right == nil {
		return (left == nil) && (right == nil)
	}
	return left.Equal(right)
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
func (e Subquery) String() string {
	var ps []string
	for _, p := range e.Parameters {
		ps = append(ps, *p.Column.TableName+"."+*p.Column.Name)
	}
	switch e.Type {
	case SubqueryScalar:
		return fmt.Sprintf("(Single %s %s)", ps, e.Query)
	case SubqueryExists:
		return fmt.Sprintf("(Exists %s %s)", ps, e.Query)
	case SubqueryIn:
		return fmt.Sprintf("(In %s %s %s)", e.In, ps, e.Query)
	case SubqueryArray:
		return fmt.Sprintf("(Array %s %s)", ps, e.Query)
	default:
		panic(e.Type)
	}
}
