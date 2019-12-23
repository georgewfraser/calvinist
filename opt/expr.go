package opt

import (
	"fmt"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type ScalarExpr interface {
	exprNode()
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

func (Literal) exprNode() {}
func (Column) exprNode()  {}
func (CallFn) exprNode()  {}

func (e Literal) String() string { return fmt.Sprintf("%#v", e.Value) }
func (e Column) String() string  { return fmt.Sprintf("%s.%s", *e.Column.TableName, *e.Column.Name) }
func (e CallFn) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(*e.Fn.Name)
	for _, a := range e.Args {
		s.WriteRune(' ')
		s.WriteString(fmt.Sprintf("%v", a))
	}
	s.WriteRune(')')
	return s.String()
}
