package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

// LogicalGet implements the FROM clause.
type LogicalGet struct {
	Table      *zetasql.ResolvedTableScanProto
	Predicates []ScalarExpr
}

// LogicalFilter implements the WHERE/HAVING clauses.
type LogicalFilter struct {
	Predicates []ScalarExpr
}

// LogicalProject implements the SELECT clause.
type LogicalProject struct {
	Exprs []Attr
}

type Attr struct {
	Expr   ScalarExpr
	Column *zetasql.ResolvedColumnProto
}

func (op Attr) String() string {
	var s strings.Builder
	if op.Expr != nil {
		s.WriteString(op.Expr.String())
		s.WriteRune(':')
	}
	s.WriteString(Column{op.Column}.String())
	return s.String()
}

// LogicalJoin implements the standard SQL joins, whether specified explicitly using JOIN or implicitly using FROM.
type LogicalJoin struct {
	JoinType   JoinType
	Predicates []ScalarExpr
}

// JoinType differentiates the various types of join in LogicalJoin.
type JoinType int

const (
	InnerJoinType JoinType = iota
	// RightJoinType is used for both left and right joins.
	// When parsing a left join, we convert it to a right join by reversing the order of left and right.
	// The left side is the build side of the join.
	RightJoinType
	OuterJoinType
	// SemiJoinType indicates a semi-join like `select 1 from customer where store_id in (select store_id from store)`.
	// Note that the left side is the build side of the join, which is the reverse of the usual convention.
	SemiJoinType
	// AntiJoinType indicates an anti-join like `select 1 from customer where store_id not in (select store_id from store)`.
	// Note that like SemiJoinType, the left side is the build side of the join.
	AntiJoinType
)

func (op JoinType) String() string {
	switch op {
	case InnerJoinType:
		return "InnerJoinType"
	case RightJoinType:
		return "RightJoinType"
	case OuterJoinType:
		return "OuterJoinType"
	case SemiJoinType:
		return "SemiJoinType"
	case AntiJoinType:
		return "AntiJoinType"
	default:
		panic(op)
	}
}

// LogicalSingleJoin implements "Single Join" from http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf
// The correlated subquery is always on the left.
type LogicalSingleJoin struct {
	Predicates []ScalarExpr
}

// LogicalMarkJoin implements "Mark Join" from http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf
// The correlated subquery is always on the left.
type LogicalMarkJoin struct {
	Mark       *zetasql.ResolvedColumnProto
	Predicates []ScalarExpr
}

// LogicalWith implements with subquery as (_) _
// The with-subquery is always on the left.
type LogicalWith struct {
	Name string
}

// LogicalGetWith reads the subquery that was created by LogicalWith.
type LogicalGetWith struct {
	With *zetasql.ResolvedWithRefScanProto
}

type LogicalAggregate struct {
	GroupBy   []*zetasql.ResolvedColumnProto
	Aggregate []CallAggregateFn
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

type LogicalSetOperation struct {
	Operation SetOp
	Distinct  bool
}

type SetOp int

const (
	UnionOperation SetOp = iota
	IntersectOperation
	ExceptOperation
)

type LogicalInsert struct {
	Table   *zetasql.ResolvedTableScanProto
	Columns []*zetasql.ResolvedColumnProto
	Rows    [][]ScalarExpr
}

type LogicalUpdate struct {
	Updates []UpdateItem
}

type UpdateItem struct {
	// If Value is nil, that means set to default
	Target, Value *zetasql.ResolvedColumnProto
}

func (op SetOp) String() string {
	switch op {
	case UnionOperation:
		return "Union"
	case IntersectOperation:
		return "Intersect"
	case ExceptOperation:
		return "Except"
	default:
		panic(op)
	}
}

type LogicalDelete struct {
	Table *zetasql.TableRefProto
}

type LogicalDML struct {
	Op DML
}

func (LogicalGet) operatorNode()          {}
func (LogicalFilter) operatorNode()       {}
func (LogicalProject) operatorNode()      {}
func (LogicalJoin) operatorNode()         {}
func (LogicalSingleJoin) operatorNode()   {}
func (LogicalMarkJoin) operatorNode()     {}
func (LogicalWith) operatorNode()         {}
func (LogicalGetWith) operatorNode()      {}
func (LogicalAggregate) operatorNode()    {}
func (LogicalLimit) operatorNode()        {}
func (LogicalSort) operatorNode()         {}
func (LogicalSetOperation) operatorNode() {}
func (LogicalInsert) operatorNode()       {}
func (LogicalUpdate) operatorNode()       {}
func (LogicalDelete) operatorNode()       {}
func (LogicalDML) operatorNode()          {}

func (LogicalGet) Type() OperatorType          { return LogicalGetType }
func (LogicalFilter) Type() OperatorType       { return LogicalFilterType }
func (LogicalProject) Type() OperatorType      { return LogicalProjectType }
func (LogicalJoin) Type() OperatorType         { return LogicalJoinType }
func (LogicalSingleJoin) Type() OperatorType   { return LogicalSingleJoinType }
func (LogicalMarkJoin) Type() OperatorType     { return LogicalMarkJoinType }
func (LogicalWith) Type() OperatorType         { return LogicalWithType }
func (LogicalGetWith) Type() OperatorType      { return LogicalGetWithType }
func (LogicalAggregate) Type() OperatorType    { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType        { return LogicalLimitType }
func (LogicalSort) Type() OperatorType         { return LogicalSortType }
func (LogicalSetOperation) Type() OperatorType { return LogicalSetOperationType }
func (LogicalInsert) Type() OperatorType       { return LogicalInsertType }
func (LogicalUpdate) Type() OperatorType       { return LogicalUpdateType }
func (LogicalDelete) Type() OperatorType       { return LogicalDeleteType }
func (LogicalDML) Type() OperatorType          { return LogicalDMLType }

func (op Attr) hash(h hash.Hash32) {
	if op.Expr != nil {
		op.Expr.hash(h)
	}
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
}
func (op OrderBy) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
	binary.Write(h, binary.LittleEndian, op.Desc)
}

func (op Attr) equal(that Attr) bool {
	if *op.Column.ColumnId != *that.Column.ColumnId {
		return false
	}
	if op.Expr == nil || that.Expr == nil {
		return op.Expr == nil && that.Expr == nil
	}
	return op.Expr.equal(that.Expr)
}

func (op OrderBy) equal(that OrderBy) bool {
	return *op.Column.ColumnId == *that.Column.ColumnId && op.Desc == that.Desc
}

func (op LogicalGet) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	if op.Table != nil {
		s.WriteRune(' ')
		s.WriteString(*op.Table.Table.FullName)
	}
	if verbose {
		for _, c := range op.Table.Parent.ColumnList {
			s.WriteRune(' ')
			s.WriteString(Column{c}.String())
		}
	}
	return s.String()
}
func (op LogicalFilter) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalProject) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writeProjects(op.Exprs, &s)
	return s.String()
}
func (op LogicalJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalSingleJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalMarkJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalWith) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Name)
	return s.String()
}
func (op LogicalGetWith) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.With.WithQueryName)
	if verbose {
		for _, c := range op.With.Parent.ColumnList {
			s.WriteRune(' ')
			s.WriteString(Column{c}.String())
		}
	}
	return s.String()
}
func (op LogicalAggregate) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for _, groupBy := range op.GroupBy {
		s.WriteRune(' ')
		s.WriteString(Column{groupBy}.String())
	}
	for _, aggregate := range op.Aggregate {
		s.WriteRune(' ')
		s.WriteString(aggregate.String())
	}
	return s.String()
}
func (op LogicalLimit) String() string {
	return fmt.Sprintf("LogicalLimit %s %s", op.Limit, op.Offset)
}
func (op LogicalSort) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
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
func (op LogicalSetOperation) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Operation.String())
	if op.Distinct {
		s.WriteString(" Distinct")
	} else {
		s.WriteString(" All")
	}
	return s.String()
}
func (op LogicalInsert) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.Table.Table.FullName)
	for _, c := range op.Columns {
		s.WriteRune(' ')
		s.WriteString(Column{c}.String())
	}
	if len(op.Rows) > 0 {
		s.WriteString(" [")
		for i, row := range op.Rows {
			s.WriteRune('(')
			for j, value := range row {
				s.WriteString(value.String())
				if j < len(row)-1 {
					s.WriteRune(' ')
				}
			}
			s.WriteRune(')')
			if i < len(op.Rows)-1 {
				s.WriteRune(' ')
			}
		}
		s.WriteRune(']')
	}
	return s.String()
}
func (op LogicalUpdate) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for _, update := range op.Updates {
		s.WriteRune(' ')
		s.WriteString(Column{update.Target}.String())
		s.WriteRune('=')
		if update.Value != nil {
			s.WriteString(Column{update.Value}.String())
		} else {
			s.WriteString("default")
		}
	}
	return s.String()
}
func (op LogicalDelete) String() string {
	var s strings.Builder
	s.WriteString("LogicalDelete ")
	s.WriteString(*op.Table.FullName)
	return s.String()
}
func (op LogicalDML) String() string {
	var s strings.Builder
	s.WriteString("LogicalDML ")
	s.WriteString(op.Op.String())
	return s.String()
}

func writePredicates(ps []ScalarExpr, s *strings.Builder) {
	for _, p := range ps {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
}

func writeProjects(projects []Attr, s *strings.Builder) {
	for _, e := range projects {
		s.WriteRune(' ')
		s.WriteString(e.String())
	}
}
func equalTable(op, that *zetasql.ResolvedTableScanProto) bool {
	if op == nil || that == nil {
		return (op == nil) && (that == nil)
	}
	// Need to identify tables on the basis of column IDs,
	// because the same table can appear multiple times in the same query plan
	// and we need separate multiExpr's for each appearence.
	return equalColumns(op.Parent.ColumnList, that.Parent.ColumnList)
}
func equalColumns(left, right []*zetasql.ResolvedColumnProto) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if *left[i].ColumnId != *right[i].ColumnId {
			return false
		}
	}
	return true
}
func equalExprs(left, right []ScalarExpr) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !left[i].equal(right[i]) {
			return false
		}
	}
	return true
}
func equalProjects(left, right []Attr) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !left[i].equal(right[i]) {
			return false
		}
	}
	return true
}
func equalAggregates(left, right []CallAggregateFn) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !left[i].equal(right[i]) {
			return false
		}
	}
	return true
}
func equalUpdateItems(left, right []UpdateItem) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if !equalUpdateItem(left[i], right[i]) {
			return false
		}
	}
	return true
}
func equalUpdateItem(left, right UpdateItem) bool {
	if *left.Target.ColumnId != *right.Target.ColumnId {
		return false
	}
	if left.Value == nil || right.Value == nil {
		return left.Value == nil && right.Value == nil
	}
	if *left.Value.ColumnId != *right.Value.ColumnId {
		return false
	}
	return true
}

type CallAggregateFn struct {
	Fn                    BuiltInFn
	Distinct, IgnoreNulls bool
	Arg, Column           *zetasql.ResolvedColumnProto
	// TODO having {max/min}, order by, limit
}

func (e CallAggregateFn) used() Scope {
	return makeScope(e.Arg)
}
func (e CallAggregateFn) correlated(inputs []Scope) bool {
	return e.Arg != nil && Column{e.Arg}.correlated(inputs)
}
func (e CallAggregateFn) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, e.Fn)
	binary.Write(h, binary.LittleEndian, e.Distinct)
	if e.Arg != nil {
		Column{e.Arg}.hash(h)
	}
	Column{e.Column}.hash(h)
}
func (e CallAggregateFn) equal(that CallAggregateFn) bool {
	if e.Fn != that.Fn {
		return false
	}
	if e.Distinct != that.Distinct {
		return false
	}
	if e.IgnoreNulls != that.IgnoreNulls {
		return false
	}
	if (e.Arg == nil || that.Arg == nil) && !(e.Arg == nil && that.Arg == nil) {
		return false
	}
	if *e.Arg.ColumnId != *that.Arg.ColumnId {
		return false
	}
	if *e.Column.ColumnId != *that.Column.ColumnId {
		return false
	}
	return true
}
func (e CallAggregateFn) String() string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(e.Fn.Name())
	if e.Distinct {
		s.WriteString(" distinct")
	}
	if e.Arg != nil {
		s.WriteRune(' ')
		s.WriteString(Column{e.Arg}.String())
	}
	s.WriteRune(')')
	s.WriteRune(':')
	s.WriteString(Column{e.Column}.String())
	return s.String()
}

func (op LogicalSetOperation) cardinality(inputs []logicalProps) int64 {
	switch op.Operation {
	case UnionOperation:
		var sum int64
		for _, input := range inputs {
			sum += input.cardinality
		}
		return sum
	case IntersectOperation:
		var min int64 = math.MaxInt64
		for _, input := range inputs {
			if input.cardinality < min {
				min = input.cardinality
			}
		}
		return min
	case ExceptOperation:
		return inputs[0].cardinality / 2 // TODO
	default:
		panic(op.Operation)
	}
}
func (op LogicalJoin) cardinality(inputs []logicalProps) int64 {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	if len(op.Predicates) == 0 {
		return left * right
	}
	switch op.JoinType {
	case InnerJoinType:
		return max(left, right)
	case RightJoinType:
		return right
	case OuterJoinType:
		return left + right
	case SemiJoinType:
		return right
	case AntiJoinType:
		return right
	default:
		panic(op.JoinType)
	}
}
func max(i, j int64) int64 {
	if i > j {
		return i
	}
	return j
}
