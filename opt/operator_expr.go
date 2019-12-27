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
	LogicalDependentJoinType
	LogicalMarkJoinType
	LogicalSingleJoinType
	LogicalInnerJoinType
	LogicalLeftJoinType
	LogicalRightJoinType
	LogicalOuterJoinType
	LogicalSemiJoinType
	LogicalAggregateType
	LogicalLimitType
	LogicalSortType

	TableFreeScanType
	SeqScanType
	FilterType
	ProjectType
	NestedLoopType
	AggregateType
	LimitType
	SortType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalDependentJoinType, LogicalMarkJoinType, LogicalSingleJoinType,
		LogicalInnerJoinType, LogicalLeftJoinType, LogicalRightJoinType,
		LogicalOuterJoinType, LogicalSemiJoinType, LogicalAggregateType,
		LogicalLimitType, LogicalSortType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType, NestedLoopType,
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
	case LogicalDependentJoinType:
		return "LogicalDependentJoinType"
	case LogicalMarkJoinType:
		return "LogicalMarkJoinType"
	case LogicalSingleJoinType:
		return "LogicalSingleJoinType"
	case LogicalInnerJoinType:
		return "LogicalInnerJoinType"
	case LogicalLeftJoinType:
		return "LogicalLeftJoinType"
	case LogicalRightJoinType:
		return "LogicalRightJoinType"
	case LogicalOuterJoinType:
		return "LogicalOuterJoinType"
	case LogicalSemiJoinType:
		return "LogicalSemiJoinType"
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

// Operator represents one node of a query plan, which has 0 or more children.
type Operator interface {
	operatorNode()
	Type() OperatorType
	logicalCost(inputs []logicalCost) logicalCost
	physicalCost(output logicalCost, inputs []logicalCost) Cost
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
	Table *zetasql.TableRefProto
}

type LogicalFilter struct {
	Predicate ScalarExpr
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
	abstractJoin
	JoinType OperatorType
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
func (abstractJoin) operatorNode()     {}
func (LogicalAggregate) operatorNode() {}
func (LogicalLimit) operatorNode()     {}
func (LogicalSort) operatorNode()      {}
func (TableFreeScan) operatorNode()    {}
func (SeqScan) operatorNode()          {}
func (Filter) operatorNode()           {}
func (Project) operatorNode()          {}
func (NestedLoop) operatorNode()       {}
func (Aggregate) operatorNode()        {}
func (Limit) operatorNode()            {}
func (Sort) operatorNode()             {}

func (Leaf) Type() OperatorType             { return LeafType }
func (LogicalGet) Type() OperatorType       { return LogicalGetType }
func (LogicalFilter) Type() OperatorType    { return LogicalFilterType }
func (LogicalProject) Type() OperatorType   { return LogicalProjectType }
func (LogicalInnerJoin) Type() OperatorType { return LogicalInnerJoinType }
func (LogicalLeftJoin) Type() OperatorType  { return LogicalLeftJoinType }
func (LogicalRightJoin) Type() OperatorType { return LogicalRightJoinType }
func (LogicalOuterJoin) Type() OperatorType { return LogicalOuterJoinType }
func (LogicalAggregate) Type() OperatorType { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType     { return LogicalLimitType }
func (LogicalSort) Type() OperatorType      { return LogicalSortType }
func (TableFreeScan) Type() OperatorType    { return TableFreeScanType }
func (SeqScan) Type() OperatorType          { return SeqScanType }
func (Filter) Type() OperatorType           { return FilterType }
func (Project) Type() OperatorType          { return ProjectType }
func (NestedLoop) Type() OperatorType       { return NestedLoopType }
func (Aggregate) Type() OperatorType        { return AggregateType }
func (Limit) Type() OperatorType            { return LimitType }
func (Sort) Type() OperatorType             { return SortType }

func (op Leaf) logicalCost(inputs []logicalCost) logicalCost { panic("leaf") }
func (op LogicalGet) logicalCost(inputs []logicalCost) logicalCost {
	var cost logicalCost
	if op.Table != nil {
		cost.cardinality = cardinality(op.Table)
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
func (op abstractJoin) logicalCost(inputs []logicalCost) logicalCost {
	var cost logicalCost
	if len(op.Predicates) == 0 {
		cost.cardinality = inputs[0].cardinality * inputs[1].cardinality
	} else {
		cost.cardinality = inputs[0].cardinality + inputs[1].cardinality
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
func (op Aggregate) logicalCost(inputs []logicalCost) logicalCost     { panic("physical") }
func (op Limit) logicalCost(inputs []logicalCost) logicalCost         { panic("physical") }
func (op Sort) logicalCost(inputs []logicalCost) logicalCost          { panic("physical") }

func (Leaf) physicalCost(output logicalCost, inputs []logicalCost) Cost             { panic("logical") }
func (LogicalGet) physicalCost(output logicalCost, inputs []logicalCost) Cost       { panic("logical") }
func (LogicalFilter) physicalCost(output logicalCost, inputs []logicalCost) Cost    { panic("logical") }
func (LogicalProject) physicalCost(output logicalCost, inputs []logicalCost) Cost   { panic("logical") }
func (abstractJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost     { panic("logical") }
func (LogicalAggregate) physicalCost(output logicalCost, inputs []logicalCost) Cost { panic("logical") }
func (LogicalLimit) physicalCost(output logicalCost, inputs []logicalCost) Cost     { panic("logical") }
func (LogicalSort) physicalCost(output logicalCost, inputs []logicalCost) Cost      { panic("logical") }
func (op TableFreeScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(0)
}
func (op SeqScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(cardinality(op.Table)*width(op.Table)) * (costCPURead + costIO)
}
func (op Filter) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op Project) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality) * costTouchCopy
}
func (op NestedLoop) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality*inputs[1].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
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

func (op Leaf) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LeafType)
}
func (op LogicalGet) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalGetType)
	if op.Table != nil {
		binary.Write(h, binary.LittleEndian, *op.Table.SerializationId)
	}
}
func (op LogicalFilter) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalFilterType)
	op.Predicate.hash(h)
}
func (op LogicalProject) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalProjectType)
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
func (op LogicalInnerJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalInnerJoinType)
	op.abstractJoin.hash(h)
}
func (op LogicalLeftJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalLeftJoinType)
	op.abstractJoin.hash(h)
}
func (op LogicalRightJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalRightJoinType)
	op.abstractJoin.hash(h)
}
func (op LogicalOuterJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalOuterJoinType)
	op.abstractJoin.hash(h)
}
func (op abstractJoin) hash(h hash.Hash32) {
	for _, p := range op.Predicates {
		p.hash(h)
	}
}
func (op LogicalAggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalAggregateType)
	for _, p := range op.GroupBy {
		p.hash(h)
	}
	for _, p := range op.Aggregate {
		p.hash(h)
	}
}
func (op LogicalLimit) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalLimitType)
	op.Limit.hash(h)
	op.Offset.hash(h)
}
func (op LogicalSort) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LogicalSortType)
	for _, o := range op.Order {
		o.hash(h)
	}
}
func (op OrderBy) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, *op.Column.ColumnId)
	binary.Write(h, binary.LittleEndian, op.Desc)
}
func (op TableFreeScan) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, TableFreeScanType)
}
func (op SeqScan) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, SeqScanType)
	op.LogicalGet.hash(h)
}
func (op Filter) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, FilterType)
	op.LogicalFilter.hash(h)
}
func (op Project) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, ProjectType)
	op.LogicalProject.hash(h)
}
func (op NestedLoop) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, NestedLoopType)
	op.abstractJoin.hash(h)
}
func (op Aggregate) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, AggregateType)
	op.LogicalAggregate.hash(h)
}
func (op Limit) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, LimitType)
	op.LogicalLimit.hash(h)
}
func (op Sort) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, SortType)
	op.LogicalSort.hash(h)
}

func (op Leaf) equal(that Operator) bool {
	_, ok := that.(Leaf)
	return ok
}
func (op LogicalGet) equal(that Operator) bool {
	if that, ok := that.(LogicalGet); ok {
		return equalTable(op.Table, that.Table)
	}
	return false
}
func equalTable(op, that *zetasql.TableRefProto) bool {
	if op == nil || that == nil {
		return (op == nil) && (that == nil)
	}
	return *op.SerializationId == *that.SerializationId
}
func (op LogicalFilter) equal(that Operator) bool {
	if that, ok := that.(LogicalFilter); ok {
		return op.Predicate.equal(that.Predicate)
	}
	return false
}
func (op LogicalProject) equal(that Operator) bool {
	if that, ok := that.(LogicalProject); ok {
		return equalProjects(op.Exprs, that.Exprs)
	}
	return false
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
func (op LogicalInnerJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalInnerJoin); ok {
		return op.abstractJoin.equal(that.abstractJoin)
	}
	return false
}
func (op LogicalLeftJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalLeftJoin); ok {
		return op.abstractJoin.equal(that.abstractJoin)
	}
	return false
}
func (op LogicalRightJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalRightJoin); ok {
		return op.abstractJoin.equal(that.abstractJoin)
	}
	return false
}
func (op LogicalOuterJoin) equal(that Operator) bool {
	if that, ok := that.(LogicalOuterJoin); ok {
		return op.abstractJoin.equal(that.abstractJoin)
	}
	return false
}
func (op abstractJoin) equal(that abstractJoin) bool {
	if len(op.Predicates) != len(that.Predicates) {
		return false
	}
	for i := range op.Predicates {
		if !op.Predicates[i].equal(that.Predicates[i]) {
			return false
		}
	}
	return true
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
		return op.abstractJoin.equal(that.abstractJoin)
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
	if op.Table == nil {
		return "LogicalGet"
	}
	return fmt.Sprintf("LogicalGet %s", *op.Table.FullName)
}
func (op LogicalFilter) String() string { return fmt.Sprintf("LogicalFilter %s", op.Predicate) }
func (op LogicalProject) String() string {
	return fmt.Sprintf("LogicalProject%s", projectsToString(op.Exprs))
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
	var s strings.Builder
	s.WriteString("NestedLoop")
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	for _, p := range op.Predicates {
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
func exprsToString(head string, predicates []ScalarExpr) string {
	var s strings.Builder
	s.WriteString(head)
	for _, p := range predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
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

func makeExpr(op Operator, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, children}
}
