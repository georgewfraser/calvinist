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
	// nil indicates no FROM clause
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
	s.WriteString(*op.Column.TableName)
	s.WriteRune('.')
	s.WriteString(*op.Column.Name)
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
	Parameters Scope
}

// LogicalMarkJoin implements "Mark Join" from http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf
// The correlated subquery is always on the left.
type LogicalMarkJoin struct {
	Mark       *zetasql.ResolvedColumnProto
	Predicates []ScalarExpr
	Parameters Scope
}

type LogicalAggregate struct {
	GroupBy, Aggregate []Attr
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
func (LogicalAggregate) Type() OperatorType    { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType        { return LogicalLimitType }
func (LogicalSort) Type() OperatorType         { return LogicalSortType }
func (LogicalSetOperation) Type() OperatorType { return LogicalSetOperationType }

func (op LogicalGet) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	if op.Table == nil {
		props.cardinality = 1
		props.schema = emptyScope
		props.free = emptyScope
		return props
	}
	props.cardinality = cardinality(op.Table.Table)
	if len(op.Predicates) > 0 {
		props.cardinality /= 2
	}
	props.schema = makeScope(op.Table.Parent.ColumnList...)
	props.free = emptyScope
	props.free = addFreePredicates(props, op.Predicates)
	return props
}
func (op LogicalFilter) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	if len(op.Predicates) > 0 {
		props.cardinality /= 2
	}
	props.schema = inputs[0].schema
	props.free = addFreePredicates(inputs[0], op.Predicates)
	return props
}
func addFreePredicates(input logicalProps, predicates []ScalarExpr) Scope {
	var copyOnWrite Scope
	for _, p := range predicates {
		for _, c := range p.used() {
			if !input.schema.Contains(c) {
				if copyOnWrite == nil {
					copyOnWrite = make(Scope)
				}
				copyOnWrite.Add(c)
			}
		}
	}
	if copyOnWrite == nil {
		return input.free
	}
	copyOnWrite.Merge(input.free)
	return copyOnWrite
}
func (op LogicalProject) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	props.schema = schemaFromAttrs(op.Exprs)
	props.free = addFreeAttrs(inputs[0], op.Exprs)
	return props
}
func schemaFromAttrs(attrs []Attr) Scope {
	schema := make(Scope)
	for _, a := range attrs {
		schema.Add(a.Column)
	}
	return schema
}
func addFreeAttrs(input logicalProps, attrs []Attr) Scope {
	var copyOnWrite Scope
	for _, a := range attrs {
		if a.Expr == nil {
			continue
		}
		for _, c := range a.Expr.used() {
			if !input.schema.Contains(c) {
				if copyOnWrite == nil {
					copyOnWrite = make(Scope)
				}
				copyOnWrite.Add(c)
			}
		}
	}
	if copyOnWrite == nil {
		return input.free
	}
	copyOnWrite.Merge(input.free)
	return copyOnWrite
}
func (op LogicalProject) addedColumns() Scope {
	scope := make(Scope)
	for _, attr := range op.Exprs {
		if attr.Expr != nil {
			scope.Add(attr.Column)
		}
	}
	return scope
}
func (op LogicalJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = op.cardinality(inputs)
	props.schema, props.free = joinLogicalProps(inputs[0], inputs[1], op.Predicates)
	return props
}
func (op LogicalJoin) cardinality(inputs []logicalProps) int64 {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	if len(op.Predicates) == 0 {
		return left * right
	}
	switch op.JoinType {
	case InnerJoinType:
		return min(left, right)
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
func min(i, j int64) int64 {
	if i < j {
		return i
	}
	return j
}
func joinLogicalProps(left, right logicalProps, predicates []ScalarExpr) (schema, free Scope) {
	schema = left.schema.Union(right.schema)
	free = left.free.Union(right.free)
	for _, p := range predicates {
		for _, c := range p.used() {
			if !schema.Contains(c) {
				free.Add(c)
			}
		}
	}
	return
}
func (op LogicalSingleJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[1].cardinality
	props.schema, props.free = joinLogicalProps(inputs[0], inputs[1], op.Predicates)
	return props
}
func (op LogicalMarkJoin) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[1].cardinality
	props.schema = inputs[1].schema.Union(makeScope(op.Mark))
	props.free = inputs[0].free.Union(inputs[1].free) // TODO this is missing IN / parameters but I think I'm going to delete it anyway
	return props
}
func (op LogicalAggregate) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality / 2
	props.schema = make(Scope)
	props.free = make(Scope)
	addFromAttrs(inputs[0], op.GroupBy, props.schema, props.free)
	addFromAttrs(inputs[0], op.Aggregate, props.schema, props.free)
	return props
}
func addFromAttrs(input logicalProps, attrs []Attr, schema, free Scope) {
	for _, attr := range attrs {
		schema.Add(attr.Column)
		if attr.Expr == nil {
			continue
		}
		for _, c := range attr.Expr.used() {
			if !input.schema.Contains(c) {
				free.Add(c)
			}
		}
	}
}
func (op LogicalLimit) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality / 2
	props.schema = inputs[0].schema
	props.free = addFreePredicates(inputs[0], []ScalarExpr{op.Limit, op.Offset})
	return props
}
func (op LogicalSort) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = inputs[0].cardinality
	props.schema = inputs[0].schema
	props.free = inputs[0].free
	return props
}
func (op LogicalSetOperation) logicalProps(inputs []logicalProps) logicalProps {
	var props logicalProps
	props.cardinality = op.cardinality(inputs)
	props.schema = inputs[0].schema
	props.free = inputs[0].schema.Union(inputs[1].schema)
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
func (LogicalAggregate) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	panic("logical")
}
func (LogicalLimit) physicalCost(output logicalProps, inputs []logicalProps) Cost { panic("logical") }
func (LogicalSort) physicalCost(output logicalProps, inputs []logicalProps) Cost  { panic("logical") }
func (LogicalSetOperation) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	panic("logical")
}

func (op LogicalGet) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	if op.Table != nil {
		binary.Write(h, binary.LittleEndian, *op.Table.Table.SerializationId)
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
func (op LogicalAggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashAttrs(op.GroupBy, h)
	hashAttrs(op.Aggregate, h)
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
func (op LogicalAggregate) equal(that Operator) bool {
	if that, ok := that.(LogicalAggregate); ok {
		return equalProjects(op.GroupBy, that.GroupBy) && equalProjects(op.Aggregate, that.Aggregate)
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
	writeParameters(op.Parameters, &s)
	return s.String()
}
func (op LogicalMarkJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	writeParameters(op.Parameters, &s)
	return s.String()
}
func (op LogicalAggregate) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writeProjects(op.GroupBy, &s)
	writeProjects(op.Aggregate, &s)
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

func writeParameters(scope Scope, s *strings.Builder) {
	if len(scope) == 0 {
		return
	}
	s.WriteRune(' ')
	s.WriteString(scope.String())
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
	return *op.Table.SerializationId == *that.Table.SerializationId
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
func equalProjects(op, that []Attr) bool {
	if len(op) != len(that) {
		return false
	}
	for i := range op {
		if !op[i].equal(that[i]) {
			return false
		}
	}
	return true
}
