package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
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
		return correlatedExprs(op.Compute, inputs)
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
		return correlatedColumns(op.GroupBy, inputs) || correlatedColumns(op.Aggregate, inputs)
	case LogicalLimit:
		return false
	case LogicalSort:
		return correlatedColumns(op.OrderBy, inputs)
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
func correlatedColumns(cs []*zetasql.ResolvedColumnProto, inputs []Scope) bool {
	for _, c := range cs {
		if (Column{c}).correlated(inputs) {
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
		return equalColumns(left.Retain, right.Retain) && equalExprs(left.Compute, right.Compute) && equalColumns(left.As, right.As)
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
		return equalColumns(left.GroupBy, right.GroupBy) &&
			equalColumns(left.Aggregate, right.Aggregate) &&
			equalFns(left.AggregateFns, right.AggregateFns) &&
			equalBools(left.Distinct, right.Distinct) &&
			equalBools(left.IgnoreNulls, right.IgnoreNulls) &&
			equalColumns(left.As, right.As)
	case LogicalLimit:
		right := right.(LogicalLimit)
		return left.Limit == right.Limit && left.Offset == right.Offset
	case LogicalSort:
		right := right.(LogicalSort)
		return equalColumns(left.OrderBy, right.OrderBy) && equalBools(left.Desc, right.Desc)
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
		return equalColumns(left.Targets, right.Targets) && equalColumns(left.Values, right.Values)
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
		hashColumns(op.Retain, h)
		hashExprs(op.Compute, h)
		hashColumns(op.As, h)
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
		hashColumns(op.Aggregate, h)
		hashFns(op.AggregateFns, h)
		hashBools(op.Distinct, h)
		hashBools(op.IgnoreNulls, h)
		hashColumns(op.As, h)
	case LogicalLimit:
		binary.Write(h, binary.LittleEndian, op.Type())
		binary.Write(h, binary.LittleEndian, op.Limit)
		binary.Write(h, binary.LittleEndian, op.Offset)
	case LogicalSort:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashColumns(op.OrderBy, h)
		hashBools(op.Desc, h)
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
		hashColumns(op.Targets, h)
		hashColumns(op.Values, h)
	case LogicalDelete:
		binary.Write(h, binary.LittleEndian, op.Type())
		h.Write([]byte(*op.Table.FullName))
	case LogicalDML:
		binary.Write(h, binary.LittleEndian, op.Type())
		hashDML(op.Op, h)
	}
}

func equalTable(op, that *zetasql.ResolvedTableScanProto) bool {
	if op == nil || that == nil {
		return (op == nil) && (that == nil)
	}
	// Need to identify tables on the basis of column IDs,
	// because the same table can appear multiple times in the same query plan
	// and we need separate multiExpr's for each appearence.
	return equalColumns(op.Parent.ColumnList, that.Parent.ColumnList)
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
func equalFns(left, right []Function) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
func equalBools(left, right []bool) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func hashExprs(ps []ScalarExpr, h hash.Hash32) {
	for _, p := range ps {
		if p == nil {
			continue
		}
		p.hash(h)
	}
}
func hashColumns(cs []*zetasql.ResolvedColumnProto, h hash.Hash32) {
	for _, c := range cs {
		if c == nil {
			continue
		}
		binary.Write(h, binary.LittleEndian, *c.ColumnId)
	}
}
func hashFns(cs []Function, h hash.Hash32) {
	for _, c := range cs {
		binary.Write(h, binary.LittleEndian, c)
	}
}
func hashBools(cs []bool, h hash.Hash32) {
	for _, c := range cs {
		binary.Write(h, binary.LittleEndian, c)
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
