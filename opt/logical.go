package opt

import (
	"fmt"
	"strings"
)

type Operator int

const (
	// LogicalGet table?
	LogicalGet Operator = iota
	LogicalQueryDerivedGet
	LogicalFilter
	// LogicalProjection [column...] [expr column...] input
	LogicalProjection
	LogicalDependentJoin
	LogicalMarkJoin
	LogicalSingleJoin
	LogicalInnerJoin
	LogicalLeftJoin
	LogicalRightJoin
	LogicalOuterJoin
	LogicalSemiJoin
	LogicalAggregateAndGroupBy
	LogicalInsert
	LogicalInsertSelect
	LogicalLimit
	LogicalDelete
	LogicalUpdate

	UpdateClause
	TableFreeScan
	SeqScan
	IndexScan
	QueryDerivedScan
	OrderBy
	Limit
	InnerNLJoin
	LeftNLJoin
	RightNLJoin
	OuterNLJoin
	InnerHashJoin
	LeftHashJoin
	RightHashJoin
	OuterHashJoin
	Insert
	InsertSelect
	Delete
	Update
	HashGroupBy
	SortGroupBy
	Aggregate

	Column
	CallScalarFn
)

var operatorNames = [...]string{
	"LogicalGet",
	"LogicalQueryDerivedGet",
	"LogicalFilter",
	"LogicalProjection",
	"LogicalDependentJoin",
	"LogicalMarkJoin",
	"LogicalSingleJoin",
	"LogicalInnerJoin",
	"LogicalLeftJoin",
	"LogicalRightJoin",
	"LogicalOuterJoin",
	"LogicalSemiJoin",
	"LogicalAggregateAndGroupBy",
	"LogicalInsert",
	"LogicalInsertSelect",
	"LogicalLimit",
	"LogicalDelete",
	"LogicalUpdate",
	"UpdateClause",
	"TableFreeScan",
	"SeqScan",
	"IndexScan",
	"QueryDerivedScan",
	"OrderBy",
	"Limit",
	"InnerNLJoin",
	"LeftNLJoin",
	"RightNLJoin",
	"OuterNLJoin",
	"InnerHashJoin",
	"LeftHashJoin",
	"RightHashJoin",
	"OuterHashJoin",
	"Insert",
	"InsertSelect",
	"Delete",
	"Update",
	"HashGroupBy",
	"SortGroupBy",
	"Aggregate",
	"Column",
	"CallScalarFn",
}

func (op Operator) String() string {
	if int(op) >= len(operatorNames) {
		panic(op)
	}
	return operatorNames[op]
}

func (op Operator) IsLogical() bool {
	return LogicalGet <= op && op <= LogicalUpdate
}

func (op Operator) IsPhysical() bool {
	return !op.IsLogical()
}

type Expr struct {
	op   Operator
	args []interface{}
}

func (t Expr) String() string {
	if len(t.args) == 0 {
		return "(" + t.op.String() + ")"
	}
	args := make([]string, len(t.args))
	for i := range t.args {
		args[i] = fmt.Sprintf("%v", t.args[i])
	}
	return fmt.Sprintf("(%s %s)", t.op, strings.Join(args, " "))
}

func expr(op Operator, args ...interface{}) Expr {
	return Expr{op, args}
}
