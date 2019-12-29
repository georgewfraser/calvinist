package opt

import (
	"hash"
	"strings"
)

// OperatorType indicates the category of an Operator.
type OperatorType int

const (
	LeafType OperatorType = iota

	LogicalGetType
	LogicalFilterType
	LogicalProjectType
	LogicalJoinType
	LogicalSingleJoinType
	LogicalMarkJoinType
	LogicalAggregateType
	LogicalLimitType
	LogicalSortType

	TableFreeScanType
	SeqScanType
	FilterType
	ProjectType
	NestedLoopType
	HashJoinType
	RecursiveSingleJoinType
	SingleJoinType
	RecursiveMarkJoinType
	MarkJoinType
	AggregateType
	LimitType
	SortType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalJoinType, LogicalSingleJoinType, LogicalMarkJoinType,
		LogicalAggregateType, LogicalLimitType, LogicalSortType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType,
		NestedLoopType, HashJoinType, RecursiveSingleJoinType, SingleJoinType, RecursiveMarkJoinType, MarkJoinType,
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
	case LogicalSingleJoinType:
		return "LogicalSingleJoinType"
	case LogicalMarkJoinType:
		return "LogicalMarkJoinType"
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
	case HashJoinType:
		return "HashJoinType"
	case RecursiveSingleJoinType:
		return "RecursiveSingleJoinType"
	case SingleJoinType:
		return "SingleJoinType"
	case RecursiveMarkJoinType:
		return "RecursiveMarkJoinType"
	case MarkJoinType:
		return "MarkJoinType"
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

func (op OperatorExpr) explain(ss *sspace, indent int, s *strings.Builder) {
	for i := 0; i < indent; i++ {
		s.WriteRune('\t')
	}
	head := op.Op.String()
	s.WriteString(head)
	s.WriteRune('\n')
	// for _, input := range op.Inputs {
	// 	input.explain(ss, indent+1, s)
	// }
	for i := len(op.Inputs) - 1; i >= 0; i-- {
		op.Inputs[i].explain(ss, indent+1, s)
	}
}

func makeExpr(op Operator, scope Scope, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, scope, children}
}
