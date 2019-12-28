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
	scope() Scope
	hash(hash.Hash32)
	equal(ScalarExpr) bool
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
	Parameters []*zetasql.ResolvedColumnProto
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

func (e Literal) scope() Scope {
	return emptyScope
}
func (e Column) scope() Scope {
	return makeScope(e.Column)
}
func (e CallFn) scope() Scope {
	return unionScope(e.Args)
}
func (e CallAggregateFn) scope() Scope {
	return unionScope(e.Args)
}
func (e Subquery) scope() Scope {
	return e.Query.Scope
}
func unionScope(exprs []ScalarExpr) Scope {
	var union []*zetasql.ResolvedColumnProto
	for _, e := range exprs {
		union = append(union, e.scope().columns...)
	}
	return makeScope(union...)
}

func (e Literal) hash(h hash.Hash32) {
	h.Write([]byte(fmt.Sprintf("%v", e.Value)))
}
func (e Column) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *e.Column.ColumnId)
}
func (e CallFn) hash(h hash.Hash32) {
	h.Write([]byte(*e.Fn.Name))
	for _, a := range e.Args {
		a.hash(h)
	}
}
func (e CallAggregateFn) hash(h hash.Hash32) {
	h.Write([]byte(*e.Fn.Name))
	for _, a := range e.Args {
		a.hash(h)
	}
}
func (e Subquery) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, int(e.Type))
	if e.In != nil {
		e.In.hash(h)
	}
	for _, p := range e.Parameters {
		binary.Write(h, binary.LittleEndian, *p.ColumnId)
	}
	e.Query.hash(h)
}

func (e Literal) equal(that ScalarExpr) bool {
	if that, ok := that.(Literal); ok {
		return reflect.DeepEqual(e.Value, that.Value)
	}
	return false
}
func (e Column) equal(that ScalarExpr) bool {
	if that, ok := that.(Column); ok {
		return *e.Column.ColumnId == *that.Column.ColumnId
	}
	return false
}
func (e CallFn) equal(that ScalarExpr) bool {
	if that, ok := that.(CallFn); ok {
		if *e.Fn.Name != *that.Fn.Name {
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
func (e CallAggregateFn) equal(that ScalarExpr) bool {
	if that, ok := that.(CallAggregateFn); ok {
		if *e.Fn.Name != *that.Fn.Name {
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
func (e Subquery) equal(that ScalarExpr) bool {
	if that, ok := that.(Subquery); ok {
		if e.Type != that.Type {
			return false
		}
		if !equalExpr(e.In, that.In) {
			return false
		}
		if len(e.Parameters) != len(that.Parameters) {
			return false
		}
		for i := range e.Parameters {
			if *e.Parameters[i].ColumnId != *that.Parameters[i].ColumnId {
				return false
			}
		}
		if !e.Query.equal(that.Query) {
			return false
		}
		return true
	}
	return false
}
func equalExpr(e, that ScalarExpr) bool {
	if e == nil || that == nil {
		return (e == nil) && (that == nil)
	}
	return e.equal(that)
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
		ps = append(ps, *p.TableName+"."+*p.Name)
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
