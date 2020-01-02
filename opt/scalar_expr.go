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
	CastType
)

type ScalarExpr interface {
	exprNode()
	// TODO used can probably be eliminated and replaced with free
	used() Scope
	correlated(inputs []Scope) bool
	hash(hash.Hash32)
	equal(ScalarExpr) bool
	String() string
}

type Literal struct {
	Value interface{}
	Type  reflect.Type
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

type Cast struct {
	Value ScalarExpr
	Type  reflect.Type
}

func (Literal) exprNode()         {}
func (Column) exprNode()          {}
func (CallFn) exprNode()          {}
func (CallAggregateFn) exprNode() {}
func (Cast) exprNode()            {}

func (e Literal) used() Scope {
	return emptyScope
}
func (e Column) used() Scope {
	return makeScope(e.Column)
}
func (e CallFn) used() Scope {
	return unionScope(e.Args)
}
func (e CallAggregateFn) used() Scope {
	return unionScope(e.Args)
}
func (e Cast) used() Scope {
	return e.Value.used()
}

func (e Literal) correlated(inputs []Scope) bool {
	return false
}
func (e Column) correlated(inputs []Scope) bool {
	for _, schema := range inputs {
		if schema.Contains(e.Column) {
			return false
		}
	}
	return true
}
func (e CallFn) correlated(inputs []Scope) bool {
	for _, a := range e.Args {
		if a.correlated(inputs) {
			return true
		}
	}
	return false
}
func (e CallAggregateFn) correlated(inputs []Scope) bool {
	for _, a := range e.Args {
		if a.correlated(inputs) {
			return true
		}
	}
	return false
}
func (e Cast) correlated(inputs []Scope) bool {
	return e.Value.correlated(inputs)
}

func (e Literal) hash(h hash.Hash32) {
	h.Write([]byte(fmt.Sprintf("%v", e.Value)))
	h.Write([]byte(fmt.Sprintf("%v", e.Type)))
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
func (e Cast) hash(h hash.Hash32) {
	e.Value.hash(h)
	h.Write([]byte(fmt.Sprintf("%v", e.Type)))
}

func (e Literal) equal(that ScalarExpr) bool {
	if that, ok := that.(Literal); ok {
		return reflect.DeepEqual(e.Value, that.Value) && reflect.DeepEqual(e.Type, that.Type)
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
func (e Cast) equal(that ScalarExpr) bool {
	if that, ok := that.(Cast); ok {
		return e.Value.equal(that.Value) && reflect.DeepEqual(e.Type, that.Type)
	}
	return false
}

func (e Literal) String() string { return fmt.Sprintf("%#v", e.Value) }
func (e Column) String() string {
	if verbose {
		return fmt.Sprintf("%s.%s~%d", *e.Column.TableName, *e.Column.Name, *e.Column.ColumnId)
	}
	return fmt.Sprintf("%s.%s", *e.Column.TableName, *e.Column.Name)
}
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
func (e Cast) String() string {
	var s strings.Builder
	s.WriteString("(Cast ")
	s.WriteString(e.Value.String())
	s.WriteRune(' ')
	s.WriteString(e.Type.Name())
	s.WriteRune(')')
	return s.String()
}

func unionScope(exprs []ScalarExpr) Scope {
	union := make(Scope)
	for _, e := range exprs {
		union.Merge(e.used())
	}
	return union
}
