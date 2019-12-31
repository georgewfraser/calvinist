package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

// Leaf is a special operator used as a wildcard in patterns,
// and used to represent "subgroup not modified" during rule.substitute.
type Leaf struct {
	gid groupID
}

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

// RecursiveSingleJoin is the canonical implementation of LogicalSingleJoin.
// It implements a correlated single-join by repeatedly calling a subquery.
// The left side is always the correlated subquery.
// It's always more efficient to decorrelate subqueries,
// but we haven't yet implemented all the techniques in
// http://www.btw-2015.de/res/proceedings/Hauptband/Wiss/Neumann-Unnesting_Arbitrary_Querie.pdf
type RecursiveSingleJoin struct {
	Parameters Scope
}

// SingleJoin implements a decorrelated single-join.
type SingleJoin struct {
	Predicates []ScalarExpr
}

// RecursiveMarkJoin is the canonical implementation of LogicalMarkJoin.
// It implements a correlated mark-join by repeatedly calling a subquery.
// It's always more efficient to decorrelate subqueries,
// but we haven't yet implemented all the techniques in
// http://www.btw-2015.de/res/proceedings/Hauptband/Wiss/Neumann-Unnesting_Arbitrary_Querie.pdf
type RecursiveMarkJoin struct {
	Parameters Scope
	Mark       *zetasql.ResolvedColumnProto
}

// MarkJoin implements a decorrelated mark-join.
type MarkJoin struct {
	Mark       *zetasql.ResolvedColumnProto
	Predicates []ScalarExpr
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

func (Leaf) operatorNode()                {}
func (TableFreeScan) operatorNode()       {}
func (SeqScan) operatorNode()             {}
func (Filter) operatorNode()              {}
func (Project) operatorNode()             {}
func (NestedLoop) operatorNode()          {}
func (HashJoin) operatorNode()            {}
func (RecursiveSingleJoin) operatorNode() {}
func (SingleJoin) operatorNode()          {}
func (RecursiveMarkJoin) operatorNode()   {}
func (MarkJoin) operatorNode()            {}
func (Aggregate) operatorNode()           {}
func (Limit) operatorNode()               {}
func (Sort) operatorNode()                {}
func (SetOperation) operatorNode()        {}

func (Leaf) Type() OperatorType                { return LeafType }
func (TableFreeScan) Type() OperatorType       { return TableFreeScanType }
func (SeqScan) Type() OperatorType             { return SeqScanType }
func (Filter) Type() OperatorType              { return FilterType }
func (Project) Type() OperatorType             { return ProjectType }
func (NestedLoop) Type() OperatorType          { return NestedLoopType }
func (HashJoin) Type() OperatorType            { return HashJoinType }
func (RecursiveSingleJoin) Type() OperatorType { return RecursiveSingleJoinType }
func (SingleJoin) Type() OperatorType          { return SingleJoinType }
func (RecursiveMarkJoin) Type() OperatorType   { return RecursiveMarkJoinType }
func (MarkJoin) Type() OperatorType            { return MarkJoinType }
func (Aggregate) Type() OperatorType           { return AggregateType }
func (Limit) Type() OperatorType               { return LimitType }
func (Sort) Type() OperatorType                { return SortType }
func (SetOperation) Type() OperatorType        { return SetOperationType }

func (op Leaf) logicalProps(inputs []logicalProps) logicalProps                { panic("leaf") }
func (op TableFreeScan) logicalProps(inputs []logicalProps) logicalProps       { panic("physical") }
func (op SeqScan) logicalProps(inputs []logicalProps) logicalProps             { panic("physical") }
func (op Filter) logicalProps(inputs []logicalProps) logicalProps              { panic("physical") }
func (op Project) logicalProps(inputs []logicalProps) logicalProps             { panic("physical") }
func (op NestedLoop) logicalProps(inputs []logicalProps) logicalProps          { panic("physical") }
func (op HashJoin) logicalProps(inputs []logicalProps) logicalProps            { panic("physical") }
func (op RecursiveSingleJoin) logicalProps(inputs []logicalProps) logicalProps { panic("physical") }
func (op SingleJoin) logicalProps(inputs []logicalProps) logicalProps          { panic("physical") }
func (op RecursiveMarkJoin) logicalProps(inputs []logicalProps) logicalProps   { panic("physical") }
func (op MarkJoin) logicalProps(inputs []logicalProps) logicalProps            { panic("physical") }
func (op Aggregate) logicalProps(inputs []logicalProps) logicalProps           { panic("physical") }
func (op Limit) logicalProps(inputs []logicalProps) logicalProps               { panic("physical") }
func (op Sort) logicalProps(inputs []logicalProps) logicalProps                { panic("physical") }
func (op SetOperation) logicalProps(inputs []logicalProps) logicalProps        { panic("physical") }

func (Leaf) physicalCost(output logicalProps, inputs []logicalProps) Cost { panic("leaf") }
func (op TableFreeScan) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(0)
}
func (op SeqScan) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	width := len(op.Table.Parent.ColumnList)
	return Cost(cardinality(op.Table.Table)*int64(width)) * (costCPURead + costIO)
}
func (op Filter) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op Project) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	return Cost(inputs[0].cardinality) * costTouchCopy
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
func (op RecursiveSingleJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	// TODO this is actually worse than nested loop because of the overhead of running a query
	left, right := inputs[0].cardinality, inputs[1].cardinality
	intermediates := left * right
	return Cost(intermediates)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op SingleJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	// TODO this is not quite the same as a hash join
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op RecursiveMarkJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	// TODO this is actually worse than nested loop because of the overhead of running a query
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left*right)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op MarkJoin) physicalCost(output logicalProps, inputs []logicalProps) Cost {
	// TODO this is not quite the same as a hash join
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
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

func (Leaf) computeScope([]Scope) Scope                { panic("leaf") }
func (TableFreeScan) computeScope([]Scope) Scope       { panic("physical") }
func (SeqScan) computeScope([]Scope) Scope             { panic("physical") }
func (Filter) computeScope([]Scope) Scope              { panic("physical") }
func (Project) computeScope([]Scope) Scope             { panic("physical") }
func (NestedLoop) computeScope([]Scope) Scope          { panic("physical") }
func (HashJoin) computeScope([]Scope) Scope            { panic("physical") }
func (RecursiveSingleJoin) computeScope([]Scope) Scope { panic("physical") }
func (SingleJoin) computeScope([]Scope) Scope          { panic("physical") }
func (RecursiveMarkJoin) computeScope([]Scope) Scope   { panic("physical") }
func (MarkJoin) computeScope([]Scope) Scope            { panic("physical") }
func (Aggregate) computeScope([]Scope) Scope           { panic("physical") }
func (Limit) computeScope([]Scope) Scope               { panic("physical") }
func (Sort) computeScope([]Scope) Scope                { panic("physical") }
func (SetOperation) computeScope([]Scope) Scope        { panic("physical") }

func (Leaf) hash(hash.Hash32)                { panic("leaf") }
func (TableFreeScan) hash(hash.Hash32)       { panic("physical") }
func (SeqScan) hash(hash.Hash32)             { panic("physical") }
func (Filter) hash(hash.Hash32)              { panic("physical") }
func (Project) hash(hash.Hash32)             { panic("physical") }
func (NestedLoop) hash(hash.Hash32)          { panic("physical") }
func (HashJoin) hash(hash.Hash32)            { panic("physical") }
func (RecursiveSingleJoin) hash(hash.Hash32) { panic("physical") }
func (SingleJoin) hash(hash.Hash32)          { panic("physical") }
func (RecursiveMarkJoin) hash(hash.Hash32)   { panic("physical") }
func (MarkJoin) hash(hash.Hash32)            { panic("physical") }
func (Aggregate) hash(hash.Hash32)           { panic("physical") }
func (Limit) hash(hash.Hash32)               { panic("physical") }
func (Sort) hash(hash.Hash32)                { panic("physical") }
func (SetOperation) hash(hash.Hash32)        { panic("physical") }

func (Leaf) equal(Operator) bool                { panic("leaf") }
func (TableFreeScan) equal(Operator) bool       { panic("physical") }
func (SeqScan) equal(Operator) bool             { panic("physical") }
func (Filter) equal(Operator) bool              { panic("physical") }
func (Project) equal(Operator) bool             { panic("physical") }
func (NestedLoop) equal(Operator) bool          { panic("physical") }
func (HashJoin) equal(Operator) bool            { panic("physical") }
func (RecursiveSingleJoin) equal(Operator) bool { panic("physical") }
func (SingleJoin) equal(Operator) bool          { panic("physical") }
func (RecursiveMarkJoin) equal(Operator) bool   { panic("physical") }
func (MarkJoin) equal(Operator) bool            { panic("physical") }
func (Aggregate) equal(Operator) bool           { panic("physical") }
func (Limit) equal(Operator) bool               { panic("physical") }
func (Sort) equal(Operator) bool                { panic("physical") }
func (SetOperation) equal(Operator) bool        { panic("physical") }

func (op Leaf) String() string {
	return fmt.Sprintf("Leaf %d", op.gid)
}
func (op TableFreeScan) String() string {
	return "TableFreeScan"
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
func (op RecursiveSingleJoin) String() string {
	var s strings.Builder
	s.WriteString("RecursiveSingleJoin")
	writeParameters(op.Parameters, &s)
	return s.String()
}
func (op SingleJoin) String() string {
	var s strings.Builder
	s.WriteString("SingleJoin")
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op RecursiveMarkJoin) String() string {
	var s strings.Builder
	s.WriteString("RecursiveMarkJoin")
	s.WriteRune(' ')
	s.WriteString(*op.Mark.TableName)
	s.WriteRune('.')
	s.WriteString(*op.Mark.Name)
	writeParameters(op.Parameters, &s)
	return s.String()
}
func (op MarkJoin) String() string {
	var s strings.Builder
	s.WriteString("MarkJoin")
	s.WriteRune(' ')
	s.WriteString(*op.Mark.TableName)
	s.WriteRune('.')
	s.WriteString(*op.Mark.Name)
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op Aggregate) String() string {
	return fmt.Sprintf("Aggregate %s", argsOnly(op.LogicalAggregate.String()))
}
func (op Limit) String() string { return fmt.Sprintf("Limit %s", argsOnly(op.LogicalLimit.String())) }
func (op Sort) String() string  { return fmt.Sprintf("Sort %s", argsOnly(op.LogicalSort.String())) }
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
