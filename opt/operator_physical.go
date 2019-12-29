package opt

import (
	"encoding/binary"
	"fmt"
	"github.com/georgewfraser/calvinist/zetasql"
	"hash"
	"math"
	"strings"
)

// Leaf is a pseudo-operator used as a wildcard in patterns.
type Leaf struct {
	gid groupID
}

// TableFreeScan is a pseudo-operator for queries with no FROM clause.
type TableFreeScan struct{}

// SeqScan reads every row of a table in physical order.
type SeqScan struct {
	LogicalGet
}

// Filter tests each row against embedded predicates.
// It's always more efficient to embed predicates into Get and Join operations, so Filter should not appear in optimized plans.
type Filter struct {
	LogicalFilter
}

// Project selects a subset of columns, and creates new columns from expressions.
type Project struct {
	LogicalProject
}

// NestedLoop joins two tables by hashing both sides of an equality predicate.
// The left side is read in its entirety and stored.
// The right side is read one tuple at a time.
// The query planner should reorder the join to place the larger input on the right side.
type NestedLoop struct {
	LogicalJoin
}

// HashJoin joins two tables by hashing both sides of an equality predicate.
// The left side is always the build side of the join.
// The query planner should reorder the join to place the larger input on the right side.
type HashJoin struct {
	JoinType                        JoinType
	EquiPredicates, OtherPredicates []ScalarExpr
}

// RecursiveSingleJoin implements a correlated single-join by repeatedly calling a subquery.
// The left side is always the correlated subquery.
// It's always more efficient to decorrelate subqueries, but we haven't yet implemented all the techniques in http://www.btw-2015.de/res/proceedings/Hauptband/Wiss/Neumann-Unnesting_Arbitrary_Querie.pdf
type RecursiveSingleJoin struct {
	Parameters Scope
}

// SingleJoin implements a decorrelated single-join.
type SingleJoin struct {
	Predicates []ScalarExpr
}

// RecursiveMarkJoin implements a correlated mark-join by repeatedly calling a subquery.
// It's always more efficient to decorrelate subqueries, but we haven't yet implemented all the techniques in http://www.btw-2015.de/res/proceedings/Hauptband/Wiss/Neumann-Unnesting_Arbitrary_Querie.pdf
type RecursiveMarkJoin struct {
	Parameters Scope
	Mark       *zetasql.ResolvedColumnProto
}

// MarkJoin implements a decorrelated mark-join.
type MarkJoin struct {
	Mark       *zetasql.ResolvedColumnProto
	Predicates []ScalarExpr
}

// Aggregate implements GROUP BY.
type Aggregate struct {
	LogicalAggregate
}

// Limit implements LIMIT / OFFSET
type Limit struct {
	LogicalLimit
}

// Sort implements ORDER BY
type Sort struct {
	LogicalSort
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

func (op Leaf) logicalCost(inputs []logicalCost) logicalCost                { panic("leaf") }
func (op TableFreeScan) logicalCost(inputs []logicalCost) logicalCost       { panic("physical") }
func (op SeqScan) logicalCost(inputs []logicalCost) logicalCost             { panic("physical") }
func (op Filter) logicalCost(inputs []logicalCost) logicalCost              { panic("physical") }
func (op Project) logicalCost(inputs []logicalCost) logicalCost             { panic("physical") }
func (op NestedLoop) logicalCost(inputs []logicalCost) logicalCost          { panic("physical") }
func (op HashJoin) logicalCost(inputs []logicalCost) logicalCost            { panic("physical") }
func (op RecursiveSingleJoin) logicalCost(inputs []logicalCost) logicalCost { panic("physical") }
func (op SingleJoin) logicalCost(inputs []logicalCost) logicalCost          { panic("physical") }
func (op RecursiveMarkJoin) logicalCost(inputs []logicalCost) logicalCost   { panic("physical") }
func (op MarkJoin) logicalCost(inputs []logicalCost) logicalCost            { panic("physical") }
func (op Aggregate) logicalCost(inputs []logicalCost) logicalCost           { panic("physical") }
func (op Limit) logicalCost(inputs []logicalCost) logicalCost               { panic("physical") }
func (op Sort) logicalCost(inputs []logicalCost) logicalCost                { panic("physical") }

func (Leaf) physicalCost(output logicalCost, inputs []logicalCost) Cost { panic("leaf") }
func (op TableFreeScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(0)
}
func (op SeqScan) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	// TODO filters are not free
	width := len(op.Table.Parent.ColumnList)
	return Cost(output.cardinality*width) * (costCPURead + costIO)
}
func (op Filter) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op Project) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	return Cost(inputs[0].cardinality) * costTouchCopy
}
func (op NestedLoop) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	storeLeftSide := Cost(left) * costTouchCopy
	insideOfLoop := Cost(left*right) * costCPUPred
	copyToNextOperator := Cost(output.cardinality) * costTouchCopy
	return storeLeftSide + insideOfLoop + copyToNextOperator
}
func (op HashJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op RecursiveSingleJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	// TODO this is actually worse than nested loop because of the overhead of running a query
	left, right := inputs[0].cardinality, inputs[1].cardinality
	intermediates := left * right
	return Cost(intermediates)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op SingleJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	// TODO this is not quite the same as a hash join
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op RecursiveMarkJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	// TODO this is actually worse than nested loop because of the overhead of running a query
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left*right)*costCPUPred + Cost(output.cardinality)*costTouchCopy
}
func (op MarkJoin) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	// TODO this is not quite the same as a hash join
	left, right := inputs[0].cardinality, inputs[1].cardinality
	return Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
}
func (op Aggregate) physicalCost(output logicalCost, inputs []logicalCost) Cost {
	costPerRow := costHashBuild + Cost(len(op.Aggregate))*costCPUApply
	return Cost(inputs[0].cardinality)*costPerRow + Cost(output.cardinality)*costTouchCopy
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

func (op Leaf) computeScope(inputs []Scope) Scope                { panic("leaf") }
func (op TableFreeScan) computeScope(inputs []Scope) Scope       { panic("physical") }
func (op SeqScan) computeScope(inputs []Scope) Scope             { panic("physical") }
func (op Filter) computeScope(inputs []Scope) Scope              { panic("physical") }
func (op Project) computeScope(inputs []Scope) Scope             { panic("physical") }
func (op NestedLoop) computeScope(inputs []Scope) Scope          { panic("physical") }
func (op HashJoin) computeScope(inputs []Scope) Scope            { panic("physical") }
func (op RecursiveSingleJoin) computeScope(inputs []Scope) Scope { panic("physical") }
func (op SingleJoin) computeScope(inputs []Scope) Scope          { panic("physical") }
func (op RecursiveMarkJoin) computeScope(inputs []Scope) Scope   { panic("physical") }
func (op MarkJoin) computeScope(inputs []Scope) Scope            { panic("physical") }
func (op Aggregate) computeScope(inputs []Scope) Scope           { panic("physical") }
func (op Limit) computeScope(inputs []Scope) Scope               { panic("physical") }
func (op Sort) computeScope(inputs []Scope) Scope                { panic("physical") }

func (op Leaf) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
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
	hashPredicates(op.EquiPredicates, h)
	hashPredicates(op.OtherPredicates, h)
}
func (op RecursiveSingleJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
}
func (op SingleJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	hashPredicates(op.Predicates, h)
}
func (op RecursiveMarkJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	binary.Write(h, binary.LittleEndian, *op.Mark.ColumnId)
}
func (op MarkJoin) hash(h hash.Hash32) {
	binary.Write(h, binary.LittleEndian, op.Type())
	binary.Write(h, binary.LittleEndian, *op.Mark.ColumnId)
	hashPredicates(op.Predicates, h)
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
func (op RecursiveSingleJoin) equal(that Operator) bool {
	_, ok := that.(RecursiveSingleJoin)
	return ok
}
func (op SingleJoin) equal(that Operator) bool {
	if that, ok := that.(SingleJoin); ok {
		return equalExprs(op.Predicates, that.Predicates)
	}
	return false
}
func (op RecursiveMarkJoin) equal(that Operator) bool {
	if that, ok := that.(RecursiveMarkJoin); ok {
		return *op.Mark.ColumnId == *that.Mark.ColumnId
	}
	return false
}
func (op MarkJoin) equal(that Operator) bool {
	if that, ok := that.(MarkJoin); ok {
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
func hashProjects(ps []Attr, h hash.Hash32) {
	for _, p := range ps {
		p.hash(h)
	}
}
