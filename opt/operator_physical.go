package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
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

// SetOperation is the canonical implementation of LogicalSetOperation.
type SetOperation struct {
	LogicalSetOperation
}

// Insert is the canonical implementation of LogicalInsert.
type Insert struct {
	LogicalInsert
}

// Update is the canonical implementation of LogicalUpdate.
type Update struct {
	LogicalUpdate
}

// Delete is the canonical implementation of LogicalDelete.
type Delete struct {
	LogicalDelete
}

// ExecuteDML implements LogicalDML except when the DML operation is `create table`.
type ExecuteDML struct {
	DML
}

// CreateTableAs implements LogicalDML when the DML operation is `create table`.
type CreateTableAs struct {
	CreateTable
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
func (Insert) operatorNode()          {}
func (Update) operatorNode()          {}
func (Delete) operatorNode()          {}
func (ExecuteDML) operatorNode()      {}
func (CreateTableAs) operatorNode()   {}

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
func (Insert) Type() OperatorType          { return InsertType }
func (Update) Type() OperatorType          { return UpdateType }
func (Delete) Type() OperatorType          { return DeleteType }
func (ExecuteDML) Type() OperatorType      { return ExecuteDMLType }
func (CreateTableAs) Type() OperatorType   { return ExecuteDMLType }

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
	return fmt.Sprintf("GetTempTable %s", argsOnly(op.LogicalGetWith.String()))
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
func (op Insert) String() string {
	return fmt.Sprintf("Insert %s", argsOnly(op.LogicalInsert.String()))
}
func (op Update) String() string {
	return fmt.Sprintf("Update %s", argsOnly(op.LogicalUpdate.String()))
}
func (op Delete) String() string {
	return fmt.Sprintf("Delete %s", argsOnly(op.LogicalDelete.String()))
}
func (op ExecuteDML) String() string {
	return fmt.Sprintf("ExecuteDML %s", op.DML.String())
}
func (op CreateTableAs) String() string {
	return fmt.Sprintf("CreateTableAs %s", op.CreateTable.String())
}

func argsOnly(s string) string {
	i := strings.IndexRune(s, ' ')
	if i == -1 {
		return ""
	}
	return s[i+1:]
}

// TODO don't these hash functions belong somewhere else?

func hashExprs(ps []ScalarExpr, h hash.Hash32) {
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
