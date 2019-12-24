package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type OperatorType int

const (
	LeafType OperatorType = iota

	LogicalGetType
	LogicalQueryDerivedGetType
	LogicalFilterType
	LogicalProjectionType
	LogicalDependentJoinType
	LogicalMarkJoinType
	LogicalSingleJoinType
	LogicalInnerJoinType
	LogicalLeftJoinType
	LogicalRightJoinType
	LogicalOuterJoinType
	LogicalSemiJoinType
	LogicalAggregateType
	LogicalInsertType
	LogicalInsertSelectType
	LogicalLimitType
	LogicalSortType
	LogicalDeleteType
	LogicalUpdateType

	UpdateClauseType
	TableFreeScanType
	SeqScanType
	IndexScanType
	QueryDerivedScanType
	OrderByType
	LimitType
	InnerNLJoinType
	LeftNLJoinType
	RightNLJoinType
	OuterNLJoinType
	InnerHashJoinType
	LeftHashJoinType
	RightHashJoinType
	OuterHashJoinType
	InsertType
	InsertSelectType
	DeleteType
	UpdateType
	HashGroupByType
	SortGroupByType
	AggregateType
)

type Operator interface {
	operatorNode()
	Type() OperatorType
	Hash(hash.Hash32)
	Equal(Operator) bool
	IsPhysical() bool
	String() string
}

type OperatorExpr struct {
	Op     Operator
	Inputs []OperatorExpr
}

func (op OperatorExpr) Hash(h hash.Hash32) {
	op.Op.Hash(h)
	for _, in := range op.Inputs {
		in.Hash(h)
	}
}

func (left OperatorExpr) Equal(right OperatorExpr) bool {
	if !left.Op.Equal(right.Op) {
		return false
	}
	if len(left.Inputs) != len(right.Inputs) {
		return false
	}
	for i := range left.Inputs {
		if !left.Inputs[i].Equal(right.Inputs[i]) {
			return false
		}
	}
	return true
}

func (op OperatorExpr) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(op.Op.String())
	for _, c := range op.Inputs {
		s.WriteRune(' ')
		s.WriteString(c.String())
	}
	s.WriteRune(')')
	return s.String()
}

type Leaf struct {
	gid groupID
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

func (Leaf) operatorNode()              {}
func (LogicalGet) operatorNode()        {}
func (LogicalFilter) operatorNode()     {}
func (LogicalProjection) operatorNode() {}
func (abstractJoin) operatorNode()      {}
func (LogicalAggregate) operatorNode()  {}
func (LogicalLimit) operatorNode()      {}
func (LogicalSort) operatorNode()       {}

func (Leaf) Type() OperatorType              { return LeafType }
func (LogicalGet) Type() OperatorType        { return LogicalGetType }
func (LogicalFilter) Type() OperatorType     { return LogicalFilterType }
func (LogicalProjection) Type() OperatorType { return LogicalProjectionType }
func (LogicalInnerJoin) Type() OperatorType  { return LogicalInnerJoinType }
func (LogicalLeftJoin) Type() OperatorType   { return LogicalLeftJoinType }
func (LogicalRightJoin) Type() OperatorType  { return LogicalRightJoinType }
func (LogicalOuterJoin) Type() OperatorType  { return LogicalOuterJoinType }
func (LogicalAggregate) Type() OperatorType  { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType      { return LogicalLimitType }
func (LogicalSort) Type() OperatorType       { return LogicalSortType }

func (op Leaf) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LeafType)
}
func (op LogicalGet) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalGetType)
	if op.Table != nil {
		binary.Write(h, binary.LittleEndian, *op.Table.SerializationId)
	}
}
func (op LogicalFilter) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalFilterType)
	op.Predicate.Hash(h)
}
func (op LogicalProjection) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalProjectionType)
	for _, e := range op.Exprs {
		e.Hash(h)
	}
}
func (p Project) Hash(h hash.Hash32) {
	if p.Expr != nil {
		p.Expr.Hash(h)
	}
	binary.Write(h, binary.LittleEndian, *p.Column.ColumnId)
}
func (op LogicalInnerJoin) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalInnerJoinType)
	hashJoin(op.abstractJoin, h)
}
func (op LogicalLeftJoin) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalLeftJoinType)
	hashJoin(op.abstractJoin, h)
}
func (op LogicalRightJoin) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalRightJoinType)
	hashJoin(op.abstractJoin, h)
}
func (op LogicalOuterJoin) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalOuterJoinType)
	hashJoin(op.abstractJoin, h)
}
func hashJoin(op abstractJoin, h hash.Hash32) {
	for _, p := range op.Predicates {
		p.Hash(h)
	}
}
func (op LogicalAggregate) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalAggregateType)
	for _, p := range op.GroupBy {
		p.Hash(h)
	}
	for _, p := range op.Aggregate {
		p.Hash(h)
	}
}
func (op LogicalLimit) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalLimitType)
	op.Limit.Hash(h)
	op.Offset.Hash(h)
}
func (op LogicalSort) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalSortType)
	for _, o := range op.Order {
		o.Hash(h)
	}
}
func (o OrderBy) Hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *o.Column.ColumnId)
	binary.Write(h, binary.LittleEndian, o.Desc)
}

func (left Leaf) Equal(right Operator) bool {
	_, ok := right.(Leaf)
	return ok
}
func (left LogicalGet) Equal(right Operator) bool {
	if right, ok := right.(LogicalGet); ok {
		return equalTable(left.Table, right.Table)
	}
	return false
}
func equalTable(left, right *zetasql.TableRefProto) bool {
	if left == nil || right == nil {
		return (left == nil) && (right == nil)
	}
	return *left.SerializationId == *right.SerializationId
}
func (left LogicalFilter) Equal(right Operator) bool {
	if right, ok := right.(LogicalFilter); ok {
		return left.Predicate.Equal(right.Predicate)
	}
	return false
}
func (left LogicalProjection) Equal(right Operator) bool {
	if right, ok := right.(LogicalProjection); ok {
		return equalProjects(left.Exprs, right.Exprs)
	}
	return false
}
func equalProjects(left, right []Project) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !left[i].Equal(right[i]) {
			return false
		}
	}
	return true
}
func (left Project) Equal(right Project) bool {
	return *left.Column.ColumnId == *right.Column.ColumnId && left.Expr.Equal(right.Expr)
}
func (left LogicalInnerJoin) Equal(right Operator) bool {
	if right, ok := right.(LogicalInnerJoin); ok {
		return equalJoin(left.abstractJoin, right.abstractJoin)
	}
	return false
}
func (left LogicalLeftJoin) Equal(right Operator) bool {
	if right, ok := right.(LogicalLeftJoin); ok {
		return equalJoin(left.abstractJoin, right.abstractJoin)
	}
	return false
}
func (left LogicalRightJoin) Equal(right Operator) bool {
	if right, ok := right.(LogicalRightJoin); ok {
		return equalJoin(left.abstractJoin, right.abstractJoin)
	}
	return false
}
func (left LogicalOuterJoin) Equal(right Operator) bool {
	if right, ok := right.(LogicalOuterJoin); ok {
		return equalJoin(left.abstractJoin, right.abstractJoin)
	}
	return false
}
func equalJoin(left, right abstractJoin) bool {
	if len(left.Predicates) != len(right.Predicates) {
		return false
	}
	for i := range left.Predicates {
		if !left.Predicates[i].Equal(right.Predicates[i]) {
			return false
		}
	}
	return true
}
func (left LogicalAggregate) Equal(right Operator) bool {
	if right, ok := right.(LogicalAggregate); ok {
		return equalProjects(left.GroupBy, right.GroupBy) && equalProjects(left.Aggregate, right.Aggregate)
	}
	return false
}
func (left LogicalLimit) Equal(right Operator) bool {
	if right, ok := right.(LogicalLimit); ok {
		return left.Limit.Equal(right.Limit) && left.Offset.Equal(right.Offset)
	}
	return false
}
func (left LogicalSort) Equal(right Operator) bool {
	if right, ok := right.(LogicalSort); ok {
		if len(left.Order) != len(right.Order) {
			return false
		}
		for i := range left.Order {
			if !left.Order[i].Equal(right.Order[i]) {
				return false
			}
		}
		return true
	}
	return false
}
func (left OrderBy) Equal(right OrderBy) bool {
	return *left.Column.ColumnId == *right.Column.ColumnId && left.Desc == right.Desc
}

func (Leaf) IsPhysical() bool              { return false }
func (LogicalGet) IsPhysical() bool        { return false }
func (LogicalFilter) IsPhysical() bool     { return false }
func (LogicalProjection) IsPhysical() bool { return false }
func (abstractJoin) IsPhysical() bool      { return false }
func (LogicalAggregate) IsPhysical() bool  { return false }
func (LogicalLimit) IsPhysical() bool      { return false }
func (LogicalSort) IsPhysical() bool       { return false }

func (op Leaf) String() string {
	return "(Leaf)"
}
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

func makeExpr(op Operator, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, children}
}
