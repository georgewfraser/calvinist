package opt

import (
	"fmt"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type OperatorExpr struct {
	Op       Operator
	Children []OperatorExpr
}

func (t OperatorExpr) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(t.Op.String())
	for _, c := range t.Children {
		s.WriteRune(' ')
		s.WriteString(c.String())
	}
	s.WriteRune(')')
	return s.String()
}

func expr(op Operator, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, children}
}

type Operator interface {
	operatorNode()
	IsPhysical() bool
	String() string
}

type LogicalGet struct {
	// nil indicates no FROM clause
	Table *zetasql.TableRefProto
}

type LogicalFilter struct {
	Predicate ScalarExpr
}

type LogicalProjection struct {
	Exprs []Project
}

type Project struct {
	Expr   ScalarExpr
	Column *zetasql.ResolvedColumnProto
}

func (p Project) String() string {
	if p.Expr == nil {
		return fmt.Sprintf("%s.%s", *p.Column.TableName, *p.Column.Name)
	}
	return fmt.Sprintf("%s:%s.%s", p.Expr, *p.Column.TableName, *p.Column.Name)
}

type abstractJoin struct {
	Predicates []ScalarExpr
}

type LogicalInnerJoin struct {
	abstractJoin
}
type LogicalLeftJoin struct {
	abstractJoin
}
type LogicalRightJoin struct {
	abstractJoin
}
type LogicalOuterJoin struct {
	abstractJoin
}

type LogicalAggregate struct {
	GroupBy, Aggregate []Project
}

type LogicalLimit struct {
	// Limit and Offset must by non-negative integers or query parameters
	Limit, Offset ScalarExpr
}

type LogicalSort struct {
	Order []OrderBy
}

type OrderBy struct {
	Column *zetasql.ResolvedColumnProto
	Desc   bool
}

func (LogicalGet) operatorNode()        {}
func (LogicalFilter) operatorNode()     {}
func (LogicalProjection) operatorNode() {}
func (abstractJoin) operatorNode()      {}
func (LogicalAggregate) operatorNode()  {}
func (LogicalLimit) operatorNode()      {}
func (LogicalSort) operatorNode()       {}

func (LogicalGet) IsPhysical() bool        { return false }
func (LogicalFilter) IsPhysical() bool     { return false }
func (LogicalProjection) IsPhysical() bool { return false }
func (abstractJoin) IsPhysical() bool      { return false }
func (LogicalAggregate) IsPhysical() bool  { return false }
func (LogicalLimit) IsPhysical() bool      { return false }
func (LogicalSort) IsPhysical() bool       { return false }

func (op LogicalGet) String() string {
	if op.Table == nil {
		return "LogicalGet"
	}
	return fmt.Sprintf("LogicalGet %s", *op.Table.FullName)
}
func (op LogicalFilter) String() string { return fmt.Sprintf("LogicalFilter %s", op.Predicate) }
func (op LogicalProjection) String() string {
	return fmt.Sprintf("LogicalProjection%s", projectsToString(op.Exprs))
}
func (op LogicalInnerJoin) String() string { return exprsToString("LogicalInnerJoin", op.Predicates) }
func (op LogicalLeftJoin) String() string  { return exprsToString("LogicalLeftJoin", op.Predicates) }
func (op LogicalRightJoin) String() string { return exprsToString("LogicalRightJoin", op.Predicates) }
func (op LogicalOuterJoin) String() string { return exprsToString("LogicalOuterJoin", op.Predicates) }
func (op LogicalAggregate) String() string {
	return fmt.Sprintf("LogicalAggregate%s%s", projectsToString(op.GroupBy), projectsToString(op.Aggregate))
}
func (op LogicalLimit) String() string { return fmt.Sprintf("LogicalLimit %s %s", op.Limit, op.Offset) }
func (op LogicalSort) String() string {
	var s strings.Builder
	s.WriteString("LogicalSort")
	for _, o := range op.Order {
		s.WriteRune(' ')
		if o.Desc {
			s.WriteRune('-')
		}
		s.WriteString(*o.Column.TableName)
		s.WriteRune('.')
		s.WriteString(*o.Column.Name)
	}
	return s.String()
}

func projectsToString(projects []Project) string {
	var s strings.Builder
	for _, e := range projects {
		s.WriteRune(' ')
		s.WriteString(e.String())
	}
	return s.String()
}
func exprsToString(head string, predicates []ScalarExpr) string {
	var s strings.Builder
	s.WriteString(head)
	for _, p := range predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	return s.String()
}

/*
	LogicalGet
	LogicalQueryDerivedGet
	LogicalFilter
	LogicalProjection
	LogicalDependentJoin
	LogicalMarkJoin
	LogicalSingleJoin
	LogicalInnerJoin
	LogicalLeftJoin
	LogicalRightJoin
	LogicalOuterJoin
	LogicalSemiJoin
	LogicalAggregate
	LogicalInsert
	LogicalInsertSelect
	LogicalLimit
	LogicalDelete
	LogicalUpdate

	UpdateClause
	TableFreeScan
	SeqScan
	IndexScan
	QueryDerivedScan
	OrderBy
	Limit
	InnerNLJoin
	LeftNLJoin
	RightNLJoin
	OuterNLJoin
	InnerHashJoin
	LeftHashJoin
	RightHashJoin
	OuterHashJoin
	Insert
	InsertSelect
	Delete
	Update
	HashGroupBy
	SortGroupBy
	Aggregate
*/
