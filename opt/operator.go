package opt

import (
	"fmt"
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
	LogicalWithType
	LogicalGetWithType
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
	SingleJoinType
	MarkJoinType
	AggregateType
	LimitType
	SortType
	SetOperationType
	CreateTempTableType
	GetTempTableType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalJoinType, LogicalSingleJoinType, LogicalMarkJoinType,
		LogicalAggregateType, LogicalLimitType, LogicalSortType, LogicalSetOperationType,
		LogicalWithType, LogicalGetWithType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType,
		NestedLoopType, HashJoinType, SingleJoinType, MarkJoinType,
		AggregateType, LimitType, SortType, SetOperationType,
		CreateTempTableType, GetTempTableType:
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
	case LogicalWithType:
		return "LogicalWithType"
	case LogicalGetWithType:
		return "LogicalGetWithType"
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
	case SingleJoinType:
		return "SingleJoinType"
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
	case CreateTempTableType:
		return "CreateTempTableType"
	case GetTempTableType:
		return "GetTempTableType"
	default:
		panic(op)
	}
}

// Operator represents one node of a query plan, which has 0 or more children.
type Operator interface {
	operatorNode()
	// Type() is an enum indicating the type of operator.
	Type() OperatorType
	hash(hash.Hash32)
	equal(Operator) bool
	String() string
}

// OperatorExpr represents an entire query plan or a fragment of a query plan as a tree,
// with an Operator at the top of the tree and 0 or more inputs to that operator.
type OperatorExpr struct {
	Op     Operator
	Inputs []OperatorExpr
	// props is only set during pattern-matching
	props *logicalProps
}

func (op OperatorExpr) correlated() bool {
	inputs := make([]Scope, len(op.Inputs))
	for i, in := range op.Inputs {
		inputs[i] = in.props.schema
	}
	if correlated(op.Op, inputs) {
		return true
	}
	for _, i := range op.Inputs {
		if i.correlated() {
			return true
		}
	}
	return false
}
func correlated(op Operator, inputs []Scope) bool {
	switch op := op.(type) {
	case Leaf:
		// We only check if the materialized part of the expression is correlated.
		// We assemble a complete, un-correlated expression tree my making sure that every part is uncorrelated from the bottome up.
		return false
	case LogicalGet:
		if op.Table == nil {
			return len(op.Predicates) > 0
		}
		scope := makeScope(op.Table.Parent.ColumnList...)
		return correlatedExprs(op.Predicates, []Scope{scope})
	case LogicalFilter:
		return correlatedExprs(op.Predicates, inputs)
	case LogicalProject:
		return correlatedAttrs(op.Exprs, inputs)
	case LogicalJoin:
		return correlatedExprs(op.Predicates, inputs)
	case LogicalSingleJoin:
		return correlatedExprs(op.Predicates, inputs)
	case LogicalMarkJoin:
		inputsWithMark := make([]Scope, len(inputs)+1)
		copy(inputsWithMark, inputs)
		inputsWithMark[len(inputs)] = makeScope(op.Mark)
		return correlatedExprs(op.Predicates, inputsWithMark)
	case LogicalWith:
		return false
	case LogicalGetWith:
		return false
	case LogicalAggregate:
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
	case LogicalLimit:
		return op.Limit.correlated(inputs) || op.Offset.correlated(inputs)
	case LogicalSort:
		for _, o := range op.Order {
			for _, schema := range inputs {
				if !schema.Contains(o.Column) {
					return true
				}
			}
		}
		return false
	case LogicalSetOperation:
		return false
	default:
		panic(op)
	}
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

func (op OperatorExpr) explain(ss *sspace, indent int, s *strings.Builder) {
	for i := 0; i < indent; i++ {
		s.WriteRune('\t')
	}
	head := op.Op.String()
	s.WriteString(head)
	for _, input := range op.Inputs {
		s.WriteRune('\n')
		input.explain(ss, indent+1, s)
	}
}

func makeExpr(op Operator, children ...OperatorExpr) OperatorExpr {
	return OperatorExpr{op, children, nil}
}

// Leaf is a special operator used as a wildcard in patterns,
// and used to represent "subgroup not modified" during rule.substitute.
type Leaf struct {
	gid groupID
}

func (Leaf) operatorNode()       {}
func (Leaf) Type() OperatorType  { return LeafType }
func (Leaf) hash(hash.Hash32)    { panic("leaf") }
func (Leaf) equal(Operator) bool { panic("leaf") }
func (op Leaf) String() string {
	return fmt.Sprintf("Leaf %d", op.gid)
}
