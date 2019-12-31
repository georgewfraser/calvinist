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
	LogicalSetOperationType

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
	SetOperationType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalJoinType, LogicalSingleJoinType, LogicalMarkJoinType,
		LogicalAggregateType, LogicalLimitType, LogicalSortType, LogicalSetOperationType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType,
		NestedLoopType, HashJoinType, RecursiveSingleJoinType, SingleJoinType, RecursiveMarkJoinType, MarkJoinType,
		AggregateType, LimitType, SortType, SetOperationType:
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
	case LogicalSetOperationType:
		return "LogicalSetOperationType"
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
	case SetOperationType:
		return "SetOperationType"
	default:
		panic(op)
	}
}

// Operator represents one node of a query plan, which has 0 or more children.
type Operator interface {
	operatorNode()
	// Type() is an enum indicating the type of operator.
	Type() OperatorType
	logicalProps(inputs []logicalProps) logicalProps
	physicalCost(output logicalProps, inputs []logicalProps) Cost
	computeScope(inputs []Scope) Scope
	hash(hash.Hash32)
	equal(Operator) bool
	String() string
}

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
	for _, input := range op.Inputs {
		input.explain(ss, indent+1, s)
	}
}

// TODO instead of explicitly passing in scope, using computeScope
func makeExpr(op Operator, scope Scope, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, scope, children}
}
