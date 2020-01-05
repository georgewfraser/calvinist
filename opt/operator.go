package opt

import (
	"encoding/binary"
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
	LogicalInsertType
	LogicalUpdateType
	LogicalDeleteType
	LogicalDMLType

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
	InsertType
	UpdateType
	DeleteType
	ExecuteDMLType
	CreateTableAsType
)

// IsPhysical indicates op is a physical operator.
func (op OperatorType) IsPhysical() bool {
	switch op {
	case LogicalGetType, LogicalFilterType, LogicalProjectType,
		LogicalJoinType, LogicalSingleJoinType, LogicalMarkJoinType,
		LogicalWithType, LogicalGetWithType,
		LogicalAggregateType, LogicalLimitType, LogicalSortType, LogicalSetOperationType,
		LogicalInsertType, LogicalUpdateType, LogicalDeleteType, LogicalDMLType:
		return false
	case LeafType, TableFreeScanType, SeqScanType, FilterType, ProjectType,
		NestedLoopType, HashJoinType, SingleJoinType, MarkJoinType,
		AggregateType, LimitType, SortType, SetOperationType,
		CreateTempTableType, GetTempTableType,
		InsertType, UpdateType, DeleteType, ExecuteDMLType, CreateTableAsType:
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
	case LogicalInsertType:
		return "LogicalInsertType"
	case LogicalUpdateType:
		return "LogicalUpdateType"
	case LogicalDeleteType:
		return "LogicalDeleteType"
	case LogicalDMLType:
		return "LogicalDMLType"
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
	case InsertType:
		return "Insert"
	case UpdateType:
		return "Update"
	case DeleteType:
		return "Delete"
	case ExecuteDMLType:
		return "ExecuteDMLType"
	case CreateTableAsType:
		return "CreateTableAsType"
	default:
		panic(op)
	}
}

// Operator represents one node of a query plan, which has 0 or more children.
type Operator interface {
	operatorNode()
	// Type() is an enum indicating the type of operator.
	Type() OperatorType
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
	if correlatedOperator(op.Op, inputs) {
		return true
	}
	for _, i := range op.Inputs {
		if i.correlated() {
			return true
		}
	}
	return false
}

func correlatedOperator(op Operator, inputs []Scope) bool {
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
	case LogicalInsert, LogicalUpdate, LogicalDelete, LogicalDML:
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

func equalOperator(left, right Operator) bool {
	if left.Type() != right.Type() {
		return false
	}
	switch left := left.(type) {
	case LogicalGet:
		right := right.(LogicalGet)
		if !equalTable(left.Table, right.Table) {
			return false
		}
		if !equalExprs(left.Predicates, right.Predicates) {
			return false
		}
		return true
	case LogicalFilter:
		right := right.(LogicalFilter)
		return equalExprs(left.Predicates, right.Predicates)
	case LogicalProject:
		right := right.(LogicalProject)
		return equalProjects(left.Exprs, right.Exprs)
	case LogicalJoin:
		right := right.(LogicalJoin)
		if left.JoinType != right.JoinType {
			return false
		}
		if !equalExprs(left.Predicates, right.Predicates) {
			return false
		}
		return true
	case LogicalSingleJoin:
		right := right.(LogicalSingleJoin)
		if !equalExprs(left.Predicates, right.Predicates) {
			return false
		}
		return true
	case LogicalMarkJoin:
		right := right.(LogicalMarkJoin)
		if *left.Mark.ColumnId != *right.Mark.ColumnId {
			return false
		}
		if !equalExprs(left.Predicates, right.Predicates) {
			return false
		}
		return true
	case LogicalWith:
		right := right.(LogicalWith)
		return left.Name == right.Name
	case LogicalGetWith:
		right := right.(LogicalGetWith)
		return equalColumns(left.With.Parent.ColumnList, right.With.Parent.ColumnList)
	case LogicalAggregate:
		right := right.(LogicalAggregate)
		return equalColumns(left.GroupBy, right.GroupBy) && equalAggregates(left.Aggregate, right.Aggregate)
	case LogicalLimit:
		right := right.(LogicalLimit)
		return left.Limit.equal(right.Limit) && left.Offset.equal(right.Offset)
	case LogicalSort:
		right := right.(LogicalSort)
		if len(left.Order) != len(right.Order) {
			return false
		}
		for i := range left.Order {
			if !left.Order[i].equal(right.Order[i]) {
				return false
			}
		}
		return true
	case LogicalSetOperation:
		right := right.(LogicalSetOperation)
		if left.Operation != right.Operation {
			return false
		}
		if left.Distinct != right.Distinct {
			return false
		}
		return true
	case LogicalInsert:
		right := right.(LogicalInsert)
		if !equalTable(left.Table, right.Table) {
			return false
		}
		if !equalColumns(left.Columns, right.Columns) {
			return false
		}
		if len(left.Rows) != len(right.Rows) {
			return false
		}
		for i := range left.Rows {
			if !equalExprs(left.Rows[i], right.Rows[i]) {
				return false
			}
		}
		return true
	case LogicalUpdate:
		right := right.(LogicalUpdate)
		return equalUpdateItems(left.Updates, right.Updates)
	case LogicalDelete:
		right := right.(LogicalDelete)
		return *left.Table.SerializationId == *right.Table.SerializationId
	case LogicalDML:
		right := right.(LogicalDML)
		return equalDML(left.Op, right.Op)
	default:
		panic(left)
	}
}

func hashOperator(op Operator, h hash.Hash32) {
	switch op := op.(type) {
	case LogicalGet:
		binary.Write(h, binary.LittleEndian, op.Type())
		if op.Table != nil {
			// Need to identify tables on the basis of column IDs,
			// because the same table can appear multiple times in the same query plan
			// and we need separate multiExpr's for each appearence.
			hashColumns(op.Table.GetParent().ColumnList, h)
		}
		hashExprs(op.Predicates, h)
	case LogicalFilter:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashExprs(op.Predicates, h)
	case LogicalProject:
		binary.Write(h, binary.LittleEndian, op.Type())
		for _, e := range op.Exprs {
			e.hash(h)
		}
	case LogicalJoin:
		binary.Write(h, binary.LittleEndian, op.JoinType)
		hashExprs(op.Predicates, h)
	case LogicalSingleJoin:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashExprs(op.Predicates, h)
	case LogicalMarkJoin:
		binary.Write(h, binary.LittleEndian, op.Type())
		binary.Write(h, binary.LittleEndian, *op.Mark.ColumnId)
		hashExprs(op.Predicates, h)
	case LogicalWith:
		binary.Write(h, binary.LittleEndian, op.Type())
		h.Write([]byte(op.Name))
	case LogicalGetWith:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashColumns(op.With.Parent.ColumnList, h)
	case LogicalAggregate:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashColumns(op.GroupBy, h)
		hashAggregates(op.Aggregate, h)
	case LogicalLimit:
		binary.Write(h, binary.LittleEndian, op.Type())
		op.Limit.hash(h)
		op.Offset.hash(h)
	case LogicalSort:
		binary.Write(h, binary.LittleEndian, op.Type())
		for _, o := range op.Order {
			o.hash(h)
		}
	case LogicalSetOperation:
		binary.Write(h, binary.LittleEndian, op.Type())
		binary.Write(h, binary.LittleEndian, op.Operation)
		binary.Write(h, binary.LittleEndian, op.Distinct)
	case LogicalInsert:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashColumns(op.Columns, h)
		for _, row := range op.Rows {
			hashExprs(row, h)
		}
	case LogicalUpdate:
		binary.Write(h, binary.LittleEndian, op.Type())
		for _, item := range op.Updates {
			binary.Write(h, binary.LittleEndian, *item.Target.ColumnId)
			if item.Value != nil {
				binary.Write(h, binary.LittleEndian, *item.Value.ColumnId)
			}
		}
	case LogicalDelete:
		binary.Write(h, binary.LittleEndian, op.Type())
		h.Write([]byte(*op.Table.FullName))
	case LogicalDML:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashDML(op.Op, h)
	}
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
