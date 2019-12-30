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
	Fn   string
	Args []ScalarExpr
}

type CallAggregateFn struct {
	Fn   string
	Args []ScalarExpr
	// TODO distinct, having {max/min}, order by, limit
}

func (Literal) exprNode()         {}
func (Column) exprNode()          {}
func (CallFn) exprNode()          {}
func (CallAggregateFn) exprNode() {}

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

func (e Literal) hash(h hash.Hash32) {
	h.Write([]byte(fmt.Sprintf("%v", e.Value)))
}
func (e Column) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *e.Column.ColumnId)
}
func (e CallFn) hash(h hash.Hash32) {
	h.Write([]byte(e.Fn))
	for _, a := range e.Args {
		a.hash(h)
	}
}
func (e CallAggregateFn) hash(h hash.Hash32) {
	h.Write([]byte(e.Fn))
	for _, a := range e.Args {
		a.hash(h)
	}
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
		if e.Fn != that.Fn {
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
		if e.Fn != that.Fn {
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

func (e Literal) String() string { return fmt.Sprintf("%#v", e.Value) }
func (e Column) String() string  { return fmt.Sprintf("%s.%s", *e.Column.TableName, *e.Column.Name) }
func (e CallFn) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(e.Fn)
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
	s.WriteString(e.Fn)
	for _, a := range e.Args {
		s.WriteRune(' ')
		s.WriteString(a.String())
	}
	s.WriteRune(')')
	return s.String()
}

func equalExpr(e, that ScalarExpr) bool {
	if e == nil || that == nil {
		return (e == nil) && (that == nil)
	}
	return e.equal(that)
}
func unionScope(exprs []ScalarExpr) Scope {
	union := makeScope()
	for _, e := range exprs {
		union = union.Union(e.scope())
	}
	return union
}
