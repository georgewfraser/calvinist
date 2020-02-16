package opt

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/txns"
	"github.com/georgewfraser/calvinist/zetasql"
)

type PhysicalOperator interface {
	Operator
	link(store txns.Reader)
	next(inputs []PhysicalOperator)
}

type (
	// TableFreeScan is a pseudo-operator for queries with no FROM clause.
	TableFreeScan struct{}

	// SeqScan is the canonical implementation of LogicalGet.
	// It reads every row of a table in physical order.
	SeqScan struct {
		LogicalGet
	}

	// IndexScan implements LogicalGet using an index.
	IndexScan struct {
		Table *zetasql.ResolvedTableScanProto
		// Index exactly matches one index of table, in order.
		Index []*zetasql.ResolvedColumnProto
		// Equals may be shorter than Index, in which case this is a prefix-scan.
		Equals []ScalarExpr
	}

	// Filter is the canonical implementation of LogicalFilter.
	Filter struct {
		LogicalFilter
	}

	// Project is the canonical implementation of LogicalProject.
	// It selects a subset of columns, and creates new columns from expressions.
	Project struct {
		LogicalProject
	}

	// NestedLoop is the canonical implementation of LogicalJoin.
	// The left side is read in its entirety and stored.
	// The right side is read one tuple at a time.
	// The query planner should reorder the join to place the larger input on the right side.
	// If there are >1 rows on both sides, it's very inefficient because it generates n^2 intermediate values.
	NestedLoop struct {
		LogicalJoin
	}

	// IndexLoop implements a join as a nested loop, where the inner part of the loop is an IndexScan.
	IndexLoop struct {
		IndexScan
		JoinType   JoinType
		Predicates []ScalarExpr
		Mark       *zetasql.ResolvedColumnProto
	}

	// HashJoin joins two tables by hashing both sides of an equality predicate.
	// It joins two tables by hashing both sides of an equality predicate.
	// The left side is always the build side of the join.
	// The query planner should reorder the join to place the larger input on the right side.
	HashJoin struct {
		JoinType            JoinType
		EquiLeft, EquiRight []ScalarExpr
		Predicates          []ScalarExpr
		Mark                *zetasql.ResolvedColumnProto
	}

	CreateTempTable struct {
		LogicalWith
	}

	GetTempTable struct {
		LogicalGetWith
	}

	// Aggregate is the canonical implementation of LogicalAggregate.
	Aggregate struct {
		LogicalAggregate
	}

	// Limit is the canonical implementation of LogicalLimit.
	Limit struct {
		LogicalLimit
	}

	// Sort is the canonical implementation of LogicalSort.
	Sort struct {
		LogicalSort
	}

	// SetOperation is the canonical implementation of LogicalSetOperation.
	SetOperation struct {
		LogicalSetOperation
	}

	// Insert is the canonical implementation of LogicalInsert.
	Insert struct {
		LogicalInsert
	}

	// Values is the canonical implementation of LogicalValues.
	Values struct {
		LogicalValues
	}

	// Update is the canonical implementation of LogicalUpdate.
	Update struct {
		LogicalUpdate
	}

	// Delete is the canonical implementation of LogicalDelete.
	Delete struct {
		LogicalDelete
	}

	// ExecuteDML implements LogicalDML except when the DML operation is `create table`.
	ExecuteDML struct {
		DML
	}

	// CreateTableAs implements LogicalDML when the DML operation is `create table`.
	CreateTableAs struct {
		CreateTable
	}
)

func (TableFreeScan) operatorNode()   {}
func (SeqScan) operatorNode()         {}
func (IndexScan) operatorNode()       {}
func (Filter) operatorNode()          {}
func (Project) operatorNode()         {}
func (NestedLoop) operatorNode()      {}
func (IndexLoop) operatorNode()       {}
func (HashJoin) operatorNode()        {}
func (CreateTempTable) operatorNode() {}
func (GetTempTable) operatorNode()    {}
func (Aggregate) operatorNode()       {}
func (Limit) operatorNode()           {}
func (Sort) operatorNode()            {}
func (SetOperation) operatorNode()    {}
func (Insert) operatorNode()          {}
func (Values) operatorNode()          {}
func (Update) operatorNode()          {}
func (Delete) operatorNode()          {}
func (ExecuteDML) operatorNode()      {}
func (CreateTableAs) operatorNode()   {}

func (TableFreeScan) Type() OperatorType   { return TableFreeScanType }
func (SeqScan) Type() OperatorType         { return SeqScanType }
func (IndexScan) Type() OperatorType       { return IndexScanType }
func (Filter) Type() OperatorType          { return FilterType }
func (Project) Type() OperatorType         { return ProjectType }
func (NestedLoop) Type() OperatorType      { return NestedLoopType }
func (IndexLoop) Type() OperatorType       { return IndexLoopType }
func (HashJoin) Type() OperatorType        { return HashJoinType }
func (CreateTempTable) Type() OperatorType { return CreateTempTableType }
func (GetTempTable) Type() OperatorType    { return GetTempTableType }
func (Aggregate) Type() OperatorType       { return AggregateType }
func (Limit) Type() OperatorType           { return LimitType }
func (Sort) Type() OperatorType            { return SortType }
func (SetOperation) Type() OperatorType    { return SetOperationType }
func (Insert) Type() OperatorType          { return InsertType }
func (Values) Type() OperatorType          { return ValuesType }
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
func (op IndexScan) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.Table.Table.FullName)
	s.WriteRune(' ')
	s.WriteRune('(')
	writeLookup(op.Index, op.Equals, &s)
	s.WriteRune(')')
	return s.String()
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
func (op IndexLoop) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	s.WriteRune(' ')
	s.WriteString(*op.Table.Table.FullName)
	s.WriteRune(' ')
	s.WriteRune('(')
	writeLookup(op.Index, op.Equals, &s)
	s.WriteRune(')')
	return s.String()
}
func (op HashJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	for _, p := range op.Predicates {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
	return s.String()
}
func (op CreateTempTable) String() string {
	return fmt.Sprintf("CreateTempTable %s", argsOnly(op.LogicalWith.String()))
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
func (op Values) String() string {
	return fmt.Sprintf("Values %s", argsOnly(op.LogicalValues.String()))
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
