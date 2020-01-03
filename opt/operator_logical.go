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
	// LeftJoinType indicates a left-join like `select 1 from customer left join store on customer.store_id = store.store_id`.
	// Note that the left side is the build side of the join, which is the reverse of the join order in the query.
	// `select 1 from customer left join store` would be translated as (LeftJoin store customer).
	// TODO eliminate left join and convert them into right join instead
	LeftJoinType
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
	case LeftJoinType:
		return "LeftJoinType"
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
type LogicalWith struct{}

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

type OrderBy struct {
	Column *zetasql.ResolvedColumnProto
	Desc   bool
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

func (op LogicalGet) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	if op.Table == nil {
		props.cardinality = 1
		props.schema = emptyScope
		return props
	}
	props.cardinality = cardinality(op.Table.Table)
	if len(op.Predicates) > 0 {
		props.cardinality /= 2
	}
	props.schema = makeScope(op.Table.Parent.ColumnList...)
	return props
}
func (op LogicalFilter) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	if len(op.Predicates) > 0 {
		props.cardinality /= 2
	}
	props.schema = inputs[0].schema
	return props
}
func (op LogicalProject) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	props.schema = schemaFromAttrs(op.Exprs)
	return props
}
func schemaFromAttrs(attrs []Attr) Scope {
	schema := make(Scope)
	for _, a := range attrs {
		schema.Add(a.Column)
	}
	return schema
}
func (op LogicalJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = op.cardinality(inputs)
	props.schema = inputs[0].schema.Union(inputs[1].schema)
	return props
}
func (op LogicalJoin) cardinality(inputs []logicalProps) int64 {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	if len(op.Predicates) == 0 {
		return left * right
	}
	switch op.JoinType {
	case InnerJoinType:
		return max(left, right)
	case LeftJoinType:
		return left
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
func (op LogicalSingleJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[1].cardinality
	props.schema = inputs[0].schema.Union(inputs[1].schema)
	return props
}
func (op LogicalMarkJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[1].cardinality
	props.schema = inputs[1].schema.Union(makeScope(op.Mark))
	return props
}
func (op LogicalWith) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[1].cardinality
	props.schema = inputs[1].schema
	return props
}
func (op LogicalGetWith) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = 1 // TODO
	props.schema = makeScope(op.With.Parent.ColumnList...)
	return props
}
func (op LogicalAggregate) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality / 2
	props.schema = make(Scope)
	props.schema.AddAll(op.GroupBy...)
	for _, call := range op.Aggregate {
		props.schema.Add(call.Column)
	}
	return props
}
func (op LogicalLimit) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality / 2
	props.schema = inputs[0].schema
	return props
}
func (op LogicalSort) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	props.schema = inputs[0].schema
	return props
}
func (op LogicalSetOperation) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = op.cardinality(inputs)
	props.schema = inputs[0].schema
	return props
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

func (LogicalGet) physicalCost(output logicalProps, inputs []logicalProps) Cost     { panic("logical") }
func (LogicalFilter) physicalCost(output logicalProps, inputs []logicalProps) Cost  { panic("logical") }
func (LogicalProject) physicalCost(output logicalProps, inputs []logicalProps) Cost { panic("logical") }
func (LogicalJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost    { panic("logical") }
func (LogicalSingleJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	panic("logical")
}
func (LogicalMarkJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost { panic("logical") }
func (LogicalWith) physicalCost(output logicalProps, inputs []logicalProps) Cost     { panic("logical") }
func (LogicalGetWith) physicalCost(output logicalProps, inputs []logicalProps) Cost  { panic("logical") }
func (LogicalAggregate) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	panic("logical")
}
func (LogicalLimit) physicalCost(output logicalProps, inputs []logicalProps) Cost { panic("logical") }
func (LogicalSort) physicalCost(output logicalProps, inputs []logicalProps) Cost  { panic("logical") }
func (LogicalSetOperation) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	panic("logical")
}

func (op LogicalGet) correlated(inputs []Scope) bool {
	if op.Table == nil {
		return len(op.Predicates) > 0
	}
	scope := makeScope(op.Table.Parent.ColumnList...)
	return correlatedExprs(op.Predicates, []Scope{scope})
}
func (op LogicalFilter) correlated(inputs []Scope) bool {
	return correlatedExprs(op.Predicates, inputs)
}
func (op LogicalProject) correlated(inputs []Scope) bool {
	return correlatedAttrs(op.Exprs, inputs)
}
func (op LogicalJoin) correlated(inputs []Scope) bool {
	return correlatedExprs(op.Predicates, inputs)
}
func (op LogicalSingleJoin) correlated(inputs []Scope) bool {
	return correlatedExprs(op.Predicates, inputs)
}
func (op LogicalMarkJoin) correlated(inputs []Scope) bool {
	inputsWithMark := make([]Scope, len(inputs)+1)
	copy(inputsWithMark, inputs)
	inputsWithMark[len(inputs)] = makeScope(op.Mark)
	return correlatedExprs(op.Predicates, inputsWithMark)
}
func (op LogicalWith) correlated(inputs []Scope) bool {
	return false
}
func (op LogicalGetWith) correlated(inputs []Scope) bool {
	return false
}
func (op LogicalAggregate) correlated(inputs []Scope) bool {
	for _, groupBy := range op.GroupBy {
		if (Column{groupBy}).correlated(inputs) {
			return true
		}
	}
	for _, aggregate := range op.Aggregate {
		if aggregate.Arg != nil && (Column{aggregate.Arg}).correlated(inputs) {
			return true
		}
	}
	return false
}
func (op LogicalLimit) correlated(inputs []Scope) bool {
	return op.Limit.correlated(inputs) || op.Offset.correlated(inputs)
}
func (op LogicalSort) correlated(inputs []Scope) bool {
	for _, o := range op.Order {
		for _, schema := range inputs {
			if !schema.Contains(o.Column) {
				return true
			}
		}
	}
	return false
}
func (op LogicalSetOperation) correlated(inputs []Scope) bool {
	return false
}
func correlatedExprs(es []ScalarExpr, inputs []Scope) bool {
	for _, e := range es {
		if e.correlated(inputs) {
			return true
		}
	}
	return false
}
func correlatedAttrs(es []Attr, inputs []Scope) bool {
	for _, e := range es {
		if e.Expr != nil && e.Expr.correlated(inputs) {
			return true
		}
	}
	return false
}

func (op LogicalGet) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	if op.Table != nil {
		// Need to identify tables on the basis of column IDs,
		// because the same table can appear multiple times in the same query plan
		// and we need separate multiExpr's for each appearence.
		hashColumns(op.Table.GetParent().ColumnList, h)
	}
	hashPredicates(op.Predicates, h)
}
func (op LogicalFilter) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashPredicates(op.Predicates, h)
}
func (op LogicalProject) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	for _, e := range op.Exprs {
		e.hash(h)
	}
}
func (op Attr) hash(h hash.Hash32) {
	if op.Expr != nil {
		op.Expr.hash(h)
	}
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
}
func (op LogicalJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.JoinType)
	hashPredicates(op.Predicates, h)
}
func (op LogicalSingleJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashPredicates(op.Predicates, h)
}
func (op LogicalMarkJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	binary.Write(h, binary.LittleEndian, *op.Mark.ColumnId)
	hashPredicates(op.Predicates, h)
}
func (op LogicalWith) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
}
func (op LogicalGetWith) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashColumns(op.With.Parent.ColumnList, h)
}
func (op LogicalAggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashColumns(op.GroupBy, h)
	hashAggregates(op.Aggregate, h)
}
func (op LogicalLimit) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.Limit.hash(h)
	op.Offset.hash(h)
}
func (op LogicalSort) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	for _, o := range op.Order {
		o.hash(h)
	}
}
func (op LogicalSetOperation) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	binary.Write(h, binary.LittleEndian, op.Operation)
	binary.Write(h, binary.LittleEndian, op.Distinct)
}
func (op OrderBy) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
	binary.Write(h, binary.LittleEndian, op.Desc)
}

func (op LogicalGet) equal(that Operator) bool {
	if that, ok := that.(LogicalGet); ok {
		if !equalTable(op.Table, that.Table) {
			return false
		}
		if !equalExprs(op.Predicates, that.Predicates) {
			return false
		}
		return true
	}
	return false
}
func (op LogicalFilter) equal(that Operator) bool {
	if that, ok := that.(LogicalFilter); ok {
		return equalExprs(op.Predicates, that.Predicates)
	}
	return false
}
func (op LogicalProject) equal(that Operator) bool {
	if that, ok := that.(LogicalProject); ok {
		return equalProjects(op.Exprs, that.Exprs)
	}
	return false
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
func (op LogicalJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalJoin); ok {
		if op.JoinType != that.JoinType {
			return false
		}
		if !equalExprs(op.Predicates, that.Predicates) {
			return false
		}
		return true
	}
	return false
}
func (op LogicalSingleJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalSingleJoin); ok {
		if !equalExprs(op.Predicates, that.Predicates) {
			return false
		}
		return true
	}
	return false
}
func (op LogicalMarkJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalMarkJoin); ok {
		if *op.Mark.ColumnId != *that.Mark.ColumnId {
			return false
		}
		if !equalExprs(op.Predicates, that.Predicates) {
			return false
		}
		return true
	}
	return false
}
func (op LogicalWith) equal(that Operator) bool {
	_, ok := that.(LogicalWith)
	return ok
}
func (op LogicalGetWith) equal(that Operator) bool {
	if that, ok := that.(LogicalGetWith); ok {
		return equalColumns(op.With.Parent.ColumnList, that.With.Parent.ColumnList)
	}
	return false
}
func (op LogicalAggregate) equal(that Operator) bool {
	if that, ok := that.(LogicalAggregate); ok {
		return equalColumns(op.GroupBy, that.GroupBy) && equalAggregates(op.Aggregate, that.Aggregate)
	}
	return false
}
func (op LogicalLimit) equal(that Operator) bool {
	if that, ok := that.(LogicalLimit); ok {
		return op.Limit.equal(that.Limit) && op.Offset.equal(that.Offset)
	}
	return false
}
func (op LogicalSort) equal(that Operator) bool {
	if that, ok := that.(LogicalSort); ok {
		if len(op.Order) != len(that.Order) {
			return false
		}
		for i := range op.Order {
			if !op.Order[i].equal(that.Order[i]) {
				return false
			}
		}
		return true
	}
	return false
}
func (op LogicalSetOperation) equal(that Operator) bool {
	if that, ok := that.(LogicalSetOperation); ok {
		if op.Operation != that.Operation {
			return false
		}
		if op.Distinct != that.Distinct {
			return false
		}
		return true
	}
	return false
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
	return reflect.TypeOf(op).Name()
}
func (op LogicalGetWith) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.With.WithQueryName)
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
