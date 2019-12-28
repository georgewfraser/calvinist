package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

// OperatorType indicates the category of an Operator.
type OperatorType int

const (
	LeafType OperatorType = iota

	LogicalGetType
	LogicalFilterType
	LogicalProjectType
	LogicalJoinType
	LogicalAggregateType
	LogicalLimitType
	LogicalSortType

	TableFreeScanType
	SeqScanType
	FilterType
	ProjectType
	NestedLoopType
	HashJoinType
	AggregateType
	LimitType
	SortType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalJoinType, LogicalAggregateType, LogicalLimitType, LogicalSortType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType,
		NestedLoopType, HashJoinType,
		AggregateType, LimitType, SortType:
		return true
	default:
		panic(op)
	}
}

func (op OperatorType) String() string {
	switch op {
	case LeafType:
		return "LeafType"
	case LogicalGetType:
		return "LogicalGetType"
	case LogicalFilterType:
		return "LogicalFilterType"
	case LogicalProjectType:
		return "LogicalProjectType"
	case LogicalJoinType:
		return "LogicalJoinType"
	case LogicalAggregateType:
		return "LogicalAggregateType"
	case LogicalLimitType:
		return "LogicalLimitType"
	case LogicalSortType:
		return "LogicalSortType"
	case TableFreeScanType:
		return "TableFreeScanType"
	case SeqScanType:
		return "SeqScanType"
	case FilterType:
		return "FilterType"
	case ProjectType:
		return "ProjectType"
	case NestedLoopType:
		return "NestedLoopType"
	case AggregateType:
		return "AggregateType"
	case LimitType:
		return "LimitType"
	case SortType:
		return "SortType"
	default:
		panic(op)
	}
}

type JoinType int

const (
	DependentJoinType JoinType = iota
	MarkJoinType
	SingleJoinType
	InnerJoinType
	LeftJoinType
	RightJoinType
	OuterJoinType
	SemiJoinType
)

func (op JoinType) String() string {
	switch op {
	case DependentJoinType:
		return "DependentJoinType"
	case MarkJoinType:
		return "MarkJoinType"
	case SingleJoinType:
		return "SingleJoinType"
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
	default:
		panic(op)
	}
}

// Operator represents one node of a query plan, which has 0 or more children.
type Operator interface {
	operatorNode()
	Type() OperatorType
	logicalCost(inputs []logicalCost) logicalCost
	physicalCost(output logicalCost, inputs []logicalCost) Cost
	computeScope(inputs []Scope) Scope
	hash(hash.Hash32)
	equal(Operator) bool
	String() string
}

// Cost is a unitless measure of the cost of a query plan.
type Cost float64

// OperatorExpr represents an entire query plan or a fragment of a query plan as a tree,
// with an Operator at the top of the tree and 0 or more inputs to that operator.
type OperatorExpr struct {
	Op     Operator
	Scope  Scope
	Inputs []OperatorExpr
}

func (op OperatorExpr) hash(h hash.Hash32) {
	op.Op.hash(h)
	for _, in := range op.Inputs {
		in.hash(h)
	}
}

func (op OperatorExpr) equal(that OperatorExpr) bool {
	if !op.Op.equal(that.Op) {
		return false
	}
	if len(op.Inputs) != len(that.Inputs) {
		return false
	}
	for i := range op.Inputs {
		if !op.Inputs[i].equal(that.Inputs[i]) {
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

// Leaf is a pseudo-operator used as a wildcard in patterns.
type Leaf struct {
	gid groupID
}

type LogicalGet struct {
	// nil indicates no FROM clause
	Table      *zetasql.ResolvedTableScanProto
	Predicates []ScalarExpr
}

type LogicalFilter struct {
	Predicates []ScalarExpr
}

type LogicalProject struct {
	Exprs []Select
}

type Select struct {
	Expr   ScalarExpr
	Column *zetasql.ResolvedColumnProto
}

func (op Select) String() string {
	if op.Expr == nil {
		return fmt.Sprintf("%s.%s", *op.Column.TableName, *op.Column.Name)
	}
	return fmt.Sprintf("%s:%s.%s", op.Expr, *op.Column.TableName, *op.Column.Name)
}

type LogicalJoin struct {
	JoinType   JoinType
	Predicates []ScalarExpr
}

type LogicalAggregate struct {
	GroupBy, Aggregate []Select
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

type TableFreeScan struct{}
type SeqScan struct {
	LogicalGet
}
type Filter struct {
	LogicalFilter
}
type Project struct {
	LogicalProject
}
type NestedLoop struct {
	LogicalJoin
}
type HashJoin struct {
	JoinType                        JoinType
	EquiPredicates, OtherPredicates []ScalarExpr
}
type Aggregate struct {
	LogicalAggregate
}
type Limit struct {
	LogicalLimit
}
type Sort struct {
	LogicalSort
}

func (Leaf) operatorNode()             {}
func (LogicalGet) operatorNode()       {}
func (LogicalFilter) operatorNode()    {}
func (LogicalProject) operatorNode()   {}
func (LogicalJoin) operatorNode()      {}
func (LogicalAggregate) operatorNode() {}
func (LogicalLimit) operatorNode()     {}
func (LogicalSort) operatorNode()      {}
func (TableFreeScan) operatorNode()    {}
func (SeqScan) operatorNode()          {}
func (Filter) operatorNode()           {}
func (Project) operatorNode()          {}
func (NestedLoop) operatorNode()       {}
func (HashJoin) operatorNode()         {}
func (Aggregate) operatorNode()        {}
func (Limit) operatorNode()            {}
func (Sort) operatorNode()             {}

func (Leaf) Type() OperatorType             { return LeafType }
func (LogicalGet) Type() OperatorType       { return LogicalGetType }
func (LogicalFilter) Type() OperatorType    { return LogicalFilterType }
func (LogicalProject) Type() OperatorType   { return LogicalProjectType }
func (LogicalJoin) Type() OperatorType      { return LogicalJoinType }
func (LogicalAggregate) Type() OperatorType { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType     { return LogicalLimitType }
func (LogicalSort) Type() OperatorType      { return LogicalSortType }
func (TableFreeScan) Type() OperatorType    { return TableFreeScanType }
func (SeqScan) Type() OperatorType          { return SeqScanType }
func (Filter) Type() OperatorType           { return FilterType }
func (Project) Type() OperatorType          { return ProjectType }
func (NestedLoop) Type() OperatorType       { return NestedLoopType }
func (HashJoin) Type() OperatorType         { return HashJoinType }
func (Aggregate) Type() OperatorType        { return AggregateType }
func (Limit) Type() OperatorType            { return LimitType }
func (Sort) Type() OperatorType             { return SortType }

func (op Leaf) logicalCost(inputs []logicalCost) logicalCost { panic("leaf") }
func (op LogicalGet) logicalCost(inputs []logicalCost) logicalCost {
	var cost logicalCost
	if op.Table != nil {
		cost.cardinality = cardinality(op.Table.Table)
	}
	if len(op.Predicates) != 0 {
		cost.cardinality = cost.cardinality / 2 // TODO
	}
	return cost
}
func (op LogicalFilter) logicalCost(inputs []logicalCost) logicalCost {
	cardinality := inputs[0].cardinality / 2 // TODO
	return logicalCost{cardinality}
}
func (op LogicalProject) logicalCost(inputs []logicalCost) logicalCost {
	var cost logicalCost
	cost.cardinality = inputs[0].cardinality
	return cost
}
func (op LogicalJoin) logicalCost(inputs []logicalCost) logicalCost {
	var cost logicalCost
	if len(op.Predicates) == 0 {
		cost.cardinality = inputs[0].cardinality * inputs[1].cardinality // TODO
	} else {
		cost.cardinality = inputs[0].cardinality + inputs[1].cardinality // TODO
	}
	return cost
}
func (op LogicalAggregate) logicalCost(inputs []logicalCost) logicalCost {
	cardinality := inputs[0].cardinality / 2 // TODO
	return logicalCost{cardinality}
}
func (op LogicalLimit) logicalCost(inputs []logicalCost) logicalCost {
	cardinality := inputs[0].cardinality / 2 // TODO
	return logicalCost{cardinality}
}
func (op LogicalSort) logicalCost(inputs []logicalCost) logicalCost {
	cardinality := inputs[0].cardinality
	return logicalCost{cardinality}
}
func (op TableFreeScan) logicalCost(inputs []logicalCost) logicalCost { panic("physical") }
func (op SeqScan) logicalCost(inputs []logicalCost) logicalCost       { panic("physical") }
func (op Filter) logicalCost(inputs []logicalCost) logicalCost        { panic("physical") }
func (op Project) logicalCost(inputs []logicalCost) logicalCost       { panic("physical") }
func (op NestedLoop) logicalCost(inputs []logicalCost) logicalCost    { panic("physical") }
func (op HashJoin) logicalCost(inputs []logicalCost) logicalCost      { panic("physical") }
func (op Aggregate) logicalCost(inputs []logicalCost) logicalCost     { panic("physical") }
func (op Limit) logicalCost(inputs []logicalCost) logicalCost         { panic("physical") }
func (op Sort) logicalCost(inputs []logicalCost) logicalCost          { panic("physical") }

func (Leaf) physicalCost(output logicalCost, inputs []logicalCost) Cost             { panic("logical") }
func (LogicalGet) physicalCost(output logicalCost, inputs []logicalCost) Cost       { panic("logical") }
func (LogicalFilter) physicalCost(output logicalCost, inputs []logicalCost) Cost    { panic("logical") }
func (LogicalProject) physicalCost(output logicalCost, inputs []logicalCost) Cost   { panic("logical") }
func (LogicalJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost      { panic("logical") }
func (LogicalAggregate) physicalCost(output logicalCost, inputs []logicalCost) Cost { panic("logical") }
func (LogicalLimit) physicalCost(output logicalCost, inputs []logicalCost) Cost     { panic("logical") }
func (LogicalSort) physicalCost(output logicalCost, inputs []logicalCost) Cost      { panic("logical") }
func (op TableFreeScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(0)
}
func (op SeqScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	height := cardinality(op.Table.Table)
	width := len(op.Table.Parent.ColumnList)
	return Cost(height*width) * (costCPURead + costIO)
}
func (op Filter) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op Project) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality) * costTouchCopy
}
func (op NestedLoop) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left*right)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op HashJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(right)*costHash + Cost(left)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op Aggregate) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	costPerRow := costHash + Cost(len(op.Aggregate))*costCPUApply + Cost(output.cardinality)*costTouchCopy
	return Cost(inputs[0].cardinality) * costPerRow
}
func (op Limit) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(0)
}
func (op Sort) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	card := float64(output.cardinality)
	if card == 0 {
		card = 1
	}
	log := 2 * card * math.Log2(card)
	return Cost(log) * costCPUCompMove
}

func (op Leaf) computeScope(inputs []Scope) Scope { panic("leaf") }
func (op LogicalGet) computeScope(inputs []Scope) Scope {
	if op.Table == nil {
		return emptyScope
	}
	return makeScope(op.Table.Parent.ColumnList...)
}
func (op LogicalFilter) computeScope(inputs []Scope) Scope { return inputs[0] }
func (op LogicalProject) computeScope(inputs []Scope) Scope {
	columns := make([]*zetasql.ResolvedColumnProto, len(op.Exprs))
	for i, sel := range op.Exprs {
		columns[i] = sel.Column
	}
	return makeScope(columns...)
}
func (op LogicalJoin) computeScope(inputs []Scope) Scope {
	return inputs[0].Union(inputs[1])
}
func (op LogicalAggregate) computeScope(inputs []Scope) Scope {
	var columns []*zetasql.ResolvedColumnProto
	for _, sel := range op.GroupBy {
		columns = append(columns, sel.Column)
	}
	for _, sel := range op.Aggregate {
		columns = append(columns, sel.Column)
	}
	return makeScope(columns...)
}
func (op LogicalLimit) computeScope(inputs []Scope) Scope  { return inputs[0] }
func (op LogicalSort) computeScope(inputs []Scope) Scope   { return inputs[0] }
func (op TableFreeScan) computeScope(inputs []Scope) Scope { return emptyScope }
func (op SeqScan) computeScope(inputs []Scope) Scope       { panic("physical") }
func (op Filter) computeScope(inputs []Scope) Scope        { panic("physical") }
func (op Project) computeScope(inputs []Scope) Scope       { panic("physical") }
func (op NestedLoop) computeScope(inputs []Scope) Scope    { panic("physical") }
func (op HashJoin) computeScope(inputs []Scope) Scope      { panic("physical") }
func (op Aggregate) computeScope(inputs []Scope) Scope     { panic("physical") }
func (op Limit) computeScope(inputs []Scope) Scope         { panic("physical") }
func (op Sort) computeScope(inputs []Scope) Scope          { panic("physical") }

func (op Leaf) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
}
func (op LogicalGet) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	if op.Table != nil {
		binary.Write(h, binary.LittleEndian, *op.Table.Table.SerializationId)
	}
	for _, p := range op.Predicates {
		p.hash(h)
	}
}
func (op LogicalFilter) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	for _, p := range op.Predicates {
		p.hash(h)
	}
}
func (op LogicalProject) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	for _, e := range op.Exprs {
		e.hash(h)
	}
}
func (op Select) hash(h hash.Hash32) {
	if op.Expr != nil {
		op.Expr.hash(h)
	}
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
}
func (op LogicalJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.JoinType)
	for _, p := range op.Predicates {
		p.hash(h)
	}
}
func (op LogicalAggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	for _, p := range op.GroupBy {
		p.hash(h)
	}
	for _, p := range op.Aggregate {
		p.hash(h)
	}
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
func (op OrderBy) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
	binary.Write(h, binary.LittleEndian, op.Desc)
}
func (op TableFreeScan) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
}
func (op SeqScan) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalGet.hash(h)
}
func (op Filter) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalFilter.hash(h)
}
func (op Project) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalProject.hash(h)
}
func (op NestedLoop) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalJoin.hash(h)
}
func (op HashJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	binary.Write(h, binary.LittleEndian, op.JoinType)
	for _, p := range op.EquiPredicates {
		p.hash(h)
	}
	for _, p := range op.OtherPredicates {
		p.hash(h)
	}
}
func (op Aggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalAggregate.hash(h)
}
func (op Limit) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalLimit.hash(h)
}
func (op Sort) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	op.LogicalSort.hash(h)
}

func (op Leaf) equal(that Operator) bool {
	_, ok := that.(Leaf)
	return ok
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
func equalTable(op, that *zetasql.ResolvedTableScanProto) bool {
	if op == nil || that == nil {
		return (op == nil) && (that == nil)
	}
	return *op.Table.SerializationId == *that.Table.SerializationId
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
func equalProjects(op, that []Select) bool {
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
func (op Select) equal(that Select) bool {
	return *op.Column.ColumnId == *that.Column.ColumnId && op.Expr.equal(that.Expr)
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
func (op OrderBy) equal(that OrderBy) bool {
	return *op.Column.ColumnId == *that.Column.ColumnId && op.Desc == that.Desc
}
func (op TableFreeScan) equal(that Operator) bool {
	_, ok := that.(TableFreeScan)
	return ok
}
func (op SeqScan) equal(that Operator) bool {
	if that, ok := that.(SeqScan); ok {
		return op.LogicalGet.equal(that.LogicalGet)
	}
	return false
}
func (op Filter) equal(that Operator) bool {
	if that, ok := that.(Filter); ok {
		return op.LogicalFilter.equal(that.LogicalFilter)
	}
	return false
}
func (op Project) equal(that Operator) bool {
	if that, ok := that.(Project); ok {
		return op.LogicalProject.equal(that.LogicalProject)
	}
	return false
}
func (op NestedLoop) equal(that Operator) bool {
	if that, ok := that.(NestedLoop); ok {
		return op.LogicalJoin.equal(that.LogicalJoin)
	}
	return false
}
func (op HashJoin) equal(that Operator) bool {
	if that, ok := that.(HashJoin); ok {
		if op.JoinType != that.JoinType {
			return false
		}
		if !equalExprs(op.EquiPredicates, that.EquiPredicates) {
			return false
		}
		if !equalExprs(op.OtherPredicates, that.OtherPredicates) {
			return false
		}
		return true
	}
	return false
}
func (op Aggregate) equal(that Operator) bool {
	if that, ok := that.(Aggregate); ok {
		return op.LogicalAggregate.equal(that.LogicalAggregate)
	}
	return false
}
func (op Limit) equal(that Operator) bool {
	if that, ok := that.(Limit); ok {
		return op.LogicalLimit.equal(that.LogicalLimit)
	}
	return false
}
func (op Sort) equal(that Operator) bool {
	if that, ok := that.(Sort); ok {
		return op.LogicalSort.equal(that.LogicalSort)
	}
	return false
}

func (op Leaf) String() string {
	return "(Leaf)"
}
func (op LogicalGet) String() string {
	var s strings.Builder
	s.WriteString("LogicalGet")
	for _, p := range op.Predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	if op.Table != nil {
		s.WriteRune(' ')
		s.WriteString(*op.Table.Table.FullName)
	}
	return s.String()
}
func (op LogicalFilter) String() string {
	var s strings.Builder
	s.WriteString("LogicalFilter")
	for _, p := range op.Predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	return s.String()
}
func (op LogicalProject) String() string {
	return fmt.Sprintf("LogicalProject%s", projectsToString(op.Exprs))
}
func (op LogicalJoin) String() string {
	var s strings.Builder
	s.WriteString("LogicalJoin")
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	for _, p := range op.Predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	return s.String()
}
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
func (op TableFreeScan) String() string {
	return fmt.Sprintf("TableFreeScan")
}
func (op SeqScan) String() string {
	return fmt.Sprintf("SeqScan %s", argsOnly(op.LogicalGet.String()))
}
func (op Filter) String() string { return fmt.Sprintf("Filter %s", argsOnly(op.LogicalFilter.String())) }
func (op Project) String() string {
	return fmt.Sprintf("Project %s", argsOnly(op.LogicalProject.String()))
}
func (op NestedLoop) String() string {
	return fmt.Sprintf("NestedLoop %s", argsOnly(op.LogicalJoin.String()))
}
func (op HashJoin) String() string {
	var s strings.Builder
	s.WriteString("HashJoin")
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	for _, p := range op.EquiPredicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	for _, p := range op.OtherPredicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	return s.String()
}
func (op Aggregate) String() string {
	return fmt.Sprintf("Aggregate %s", argsOnly(op.LogicalAggregate.String()))
}
func (op Limit) String() string { return fmt.Sprintf("Limit %s", argsOnly(op.LogicalLimit.String())) }
func (op Sort) String() string  { return fmt.Sprintf("Sort %s", argsOnly(op.LogicalSort.String())) }

func projectsToString(projects []Select) string {
	var s strings.Builder
	for _, e := range projects {
		s.WriteRune(' ')
		s.WriteString(e.String())
	}
	return s.String()
}
func argsOnly(s string) string {
	i := strings.IndexRune(s, ' ')
	if i == -1 {
		return ""
	}
	return s[i+1:]
}

func makeExpr(op Operator, scope Scope, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, scope, children}
}
