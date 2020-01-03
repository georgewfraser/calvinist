package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

// TableFreeScan is a pseudo-operator for queries with no FROM clause.
type TableFreeScan struct{}

// SeqScan is the canonical implementation of LogicalGet.
// It reads every row of a table in physical order.
type SeqScan struct {
	LogicalGet
}

// Filter is the canonical implementation of LogicalFilter.
// It's always more efficient to embed predicates into Get and Join operations, so Filter should not appear in optimized plans.
type Filter struct {
	LogicalFilter
}

// Project is the canonical implementation of LogicalProject.
// It selects a subset of columns, and creates new columns from expressions.
type Project struct {
	LogicalProject
}

// NestedLoop is the canonical implementation of LogicalJoin.
// The left side is read in its entirety and stored.
// The right side is read one tuple at a time.
// The query planner should reorder the join to place the larger input on the right side.
// If there are >1 rows on both sides, it's very inefficient because it generates n^2 intermediate values.
type NestedLoop struct {
	LogicalJoin
}

// HashJoin joins two tables by hashing both sides of an equality predicate.
// It joins two tables by hashing both sides of an equality predicate.
// The left side is always the build side of the join.
// The query planner should reorder the join to place the larger input on the right side.
type HashJoin struct {
	JoinType                        JoinType
	EquiPredicates, OtherPredicates []ScalarExpr
}

// SingleJoin implements a decorrelated single-join.
type SingleJoin struct {
	Predicates []ScalarExpr
}

// MarkJoin implements a decorrelated mark-join.
type MarkJoin struct {
	Mark       *zetasql.ResolvedColumnProto
	Predicates []ScalarExpr
}

type CreateTempTable struct{}

type GetTempTable struct {
	LogicalGetWith
}

// Aggregate is the canonical implementation of LogicalAggregate.
type Aggregate struct {
	LogicalAggregate
}

// Limit is the canonical implementation of LogicalLimit.
type Limit struct {
	LogicalLimit
}

// Sort is the canonical implementation of LogicalSort.
type Sort struct {
	LogicalSort
}

// SetOperation is the canonical implementation of LogicalSetOperation
type SetOperation struct {
	LogicalSetOperation
}

func (TableFreeScan) operatorNode()   {}
func (SeqScan) operatorNode()         {}
func (Filter) operatorNode()          {}
func (Project) operatorNode()         {}
func (NestedLoop) operatorNode()      {}
func (HashJoin) operatorNode()        {}
func (SingleJoin) operatorNode()      {}
func (MarkJoin) operatorNode()        {}
func (CreateTempTable) operatorNode() {}
func (GetTempTable) operatorNode()    {}
func (Aggregate) operatorNode()       {}
func (Limit) operatorNode()           {}
func (Sort) operatorNode()            {}
func (SetOperation) operatorNode()    {}

func (TableFreeScan) Type() OperatorType   { return TableFreeScanType }
func (SeqScan) Type() OperatorType         { return SeqScanType }
func (Filter) Type() OperatorType          { return FilterType }
func (Project) Type() OperatorType         { return ProjectType }
func (NestedLoop) Type() OperatorType      { return NestedLoopType }
func (HashJoin) Type() OperatorType        { return HashJoinType }
func (SingleJoin) Type() OperatorType      { return SingleJoinType }
func (MarkJoin) Type() OperatorType        { return MarkJoinType }
func (CreateTempTable) Type() OperatorType { return CreateTempTableType }
func (GetTempTable) Type() OperatorType    { return GetTempTableType }
func (Aggregate) Type() OperatorType       { return AggregateType }
func (Limit) Type() OperatorType           { return LimitType }
func (Sort) Type() OperatorType            { return SortType }
func (SetOperation) Type() OperatorType    { return SetOperationType }

func (op TableFreeScan) logicalProps(inputs []logicalProps) logicalProps   { panic("physical") }
func (op SeqScan) logicalProps(inputs []logicalProps) logicalProps         { panic("physical") }
func (op Filter) logicalProps(inputs []logicalProps) logicalProps          { panic("physical") }
func (op Project) logicalProps(inputs []logicalProps) logicalProps         { panic("physical") }
func (op NestedLoop) logicalProps(inputs []logicalProps) logicalProps      { panic("physical") }
func (op HashJoin) logicalProps(inputs []logicalProps) logicalProps        { panic("physical") }
func (op SingleJoin) logicalProps(inputs []logicalProps) logicalProps      { panic("physical") }
func (op MarkJoin) logicalProps(inputs []logicalProps) logicalProps        { panic("physical") }
func (op CreateTempTable) logicalProps(inputs []logicalProps) logicalProps { panic("physical") }
func (op GetTempTable) logicalProps(inputs []logicalProps) logicalProps    { panic("physical") }
func (op Aggregate) logicalProps(inputs []logicalProps) logicalProps       { panic("physical") }
func (op Limit) logicalProps(inputs []logicalProps) logicalProps           { panic("physical") }
func (op Sort) logicalProps(inputs []logicalProps) logicalProps            { panic("physical") }
func (op SetOperation) logicalProps(inputs []logicalProps) logicalProps    { panic("physical") }

func (op TableFreeScan) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(0)
}
func (op SeqScan) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	width := int64(len(op.Table.Parent.ColumnList))
	length := cardinality(op.Table.Table)
	return Cost(length*width) * (costCPUReadWrite + costIO)
}
func (op Filter) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op Project) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(output.cardinality) * costTouchCopy
}
func (op NestedLoop) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	storeLeftSide := Cost(left) * costTouchCopy
	insideOfLoop := Cost(left*right) * costCPUPred
	copyToNextOperator := Cost(output.cardinality) * costTouchCopy
	return storeLeftSide + insideOfLoop + copyToNextOperator
}
func (op HashJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op SingleJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op MarkJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	// We pay the cost of output twice so that (Project true:$mark (SemiJoin _ _)) is the same cost as (MarkJoin _ _)
	// If we ever allow pushing predicates into joins, filters, and table scans, we will want to eliminate this
	outputAndProjectMark := Cost(output.cardinality) * costTouchCopy * 2
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + outputAndProjectMark
}
func (op CreateTempTable) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	width := int64(inputs[0].schema.Size())
	length := inputs[0].cardinality
	return Cost(length*width) * (costCPUReadWrite + costIO)
}
func (op GetTempTable) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	width := int64(len(op.With.Parent.ColumnList))
	length := int64(1) // TODO
	return Cost(length*width) * (costCPUReadWrite + costIO)
}
func (op Aggregate) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	costPerRow := costHashBuild + Cost(len(op.Aggregate))*costCPUApply
	return Cost(inputs[0].cardinality)*costPerRow + Cost(output.cardinality)*costTouchCopy
}
func (op Limit) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(0)
}
func (op Sort) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	card := float64(output.cardinality)
	if card == 0 {
		card = 1
	}
	log := 2 * card * math.Log2(card)
	return Cost(log) * costCPUCompMove
}
func (op SetOperation) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(output.cardinality) * costTouchCopy
}

func (TableFreeScan) correlated(inputs []Scope) bool   { panic("physical") }
func (SeqScan) correlated(inputs []Scope) bool         { panic("physical") }
func (Filter) correlated(inputs []Scope) bool          { panic("physical") }
func (Project) correlated(inputs []Scope) bool         { panic("physical") }
func (NestedLoop) correlated(inputs []Scope) bool      { panic("physical") }
func (HashJoin) correlated(inputs []Scope) bool        { panic("physical") }
func (SingleJoin) correlated(inputs []Scope) bool      { panic("physical") }
func (MarkJoin) correlated(inputs []Scope) bool        { panic("physical") }
func (CreateTempTable) correlated(inputs []Scope) bool { panic("physical") }
func (GetTempTable) correlated(inputs []Scope) bool    { panic("physical") }
func (Aggregate) correlated(inputs []Scope) bool       { panic("physical") }
func (Limit) correlated(inputs []Scope) bool           { panic("physical") }
func (Sort) correlated(inputs []Scope) bool            { panic("physical") }
func (SetOperation) correlated(inputs []Scope) bool    { panic("physical") }

func (TableFreeScan) hash(hash.Hash32)   { panic("physical") }
func (SeqScan) hash(hash.Hash32)         { panic("physical") }
func (Filter) hash(hash.Hash32)          { panic("physical") }
func (Project) hash(hash.Hash32)         { panic("physical") }
func (NestedLoop) hash(hash.Hash32)      { panic("physical") }
func (HashJoin) hash(hash.Hash32)        { panic("physical") }
func (SingleJoin) hash(hash.Hash32)      { panic("physical") }
func (MarkJoin) hash(hash.Hash32)        { panic("physical") }
func (CreateTempTable) hash(hash.Hash32) { panic("physical") }
func (GetTempTable) hash(hash.Hash32)    { panic("physical") }
func (Aggregate) hash(hash.Hash32)       { panic("physical") }
func (Limit) hash(hash.Hash32)           { panic("physical") }
func (Sort) hash(hash.Hash32)            { panic("physical") }
func (SetOperation) hash(hash.Hash32)    { panic("physical") }

func (TableFreeScan) equal(Operator) bool   { panic("physical") }
func (SeqScan) equal(Operator) bool         { panic("physical") }
func (Filter) equal(Operator) bool          { panic("physical") }
func (Project) equal(Operator) bool         { panic("physical") }
func (NestedLoop) equal(Operator) bool      { panic("physical") }
func (HashJoin) equal(Operator) bool        { panic("physical") }
func (SingleJoin) equal(Operator) bool      { panic("physical") }
func (MarkJoin) equal(Operator) bool        { panic("physical") }
func (CreateTempTable) equal(Operator) bool { panic("physical") }
func (GetTempTable) equal(Operator) bool    { panic("physical") }
func (Aggregate) equal(Operator) bool       { panic("physical") }
func (Limit) equal(Operator) bool           { panic("physical") }
func (Sort) equal(Operator) bool            { panic("physical") }
func (SetOperation) equal(Operator) bool    { panic("physical") }

func (op TableFreeScan) String() string {
	return "TableFreeScan"
}
func (op SeqScan) String() string {
	return fmt.Sprintf("SeqScan %s", argsOnly(op.LogicalGet.String()))
}
func (op Filter) String() string {
	return fmt.Sprintf("Filter %s", argsOnly(op.LogicalFilter.String()))
}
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
func (op SingleJoin) String() string {
	var s strings.Builder
	s.WriteString("SingleJoin")
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op MarkJoin) String() string {
	var s strings.Builder
	s.WriteString("MarkJoin")
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op CreateTempTable) String() string {
	return "CreateTempTable"
}
func (op GetTempTable) String() string {
	return fmt.Sprint("GetTempTable ", *op.With.WithQueryName)
}
func (op Aggregate) String() string {
	return fmt.Sprintf("Aggregate %s", argsOnly(op.LogicalAggregate.String()))
}
func (op Limit) String() string {
	return fmt.Sprintf("Limit %s", argsOnly(op.LogicalLimit.String()))
}
func (op Sort) String() string {
	return fmt.Sprintf("Sort %s", argsOnly(op.LogicalSort.String()))
}
func (op SetOperation) String() string {
	return fmt.Sprintf("SetOperation %s", argsOnly(op.LogicalSetOperation.String()))
}

func argsOnly(s string) string {
	i := strings.IndexRune(s, ' ')
	if i == -1 {
		return ""
	}
	return s[i+1:]
}

func hashPredicates(ps []ScalarExpr, h hash.Hash32) {
	for _, p := range ps {
		p.hash(h)
	}
}
func hashAttrs(ps []Attr, h hash.Hash32) {
	for _, p := range ps {
		p.hash(h)
	}
}
func hashColumns(cs []*zetasql.ResolvedColumnProto, h hash.Hash32) {
	for _, c := range cs {
		binary.Write(h, binary.LittleEndian, *c.ColumnId)
	}
}
func hashAggregates(as []CallAggregateFn, h hash.Hash32) {
	for _, a := range as {
		a.hash(h)
	}
}
