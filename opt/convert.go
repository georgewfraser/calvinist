package opt

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zetasql"
)

func Convert(q *zetasql.AnyResolvedStatementProto) OperatorExpr {
	var conv converter
	result := conv.convertAnyStmt(q)
	for i, c := range conv.createdColumns {
		*c.ColumnId = conv.maxColumnId + 1 + int64(i)
	}
	return result
}

type converter struct {
	createdColumns []*zetasql.ResolvedColumnProto
	maxColumnId    int64
}

func (conv *converter) checkColumns(cs []*zetasql.ResolvedColumnProto) {
	for _, c := range cs {
		if *c.ColumnId > conv.maxColumnId {
			conv.maxColumnId = *c.ColumnId
		}
	}
}

func (conv *converter) convertAnyStmt(q *zetasql.AnyResolvedStatementProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedStatementProto_ResolvedExplainStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode:
		return conv.convertQueryStmt(node.ResolvedQueryStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateStatementNode:
		switch node := node.ResolvedCreateStatementNode.Node.(type) {
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateFunctionStmtNode:
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateTableFunctionStmtNode:
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateIndexStmtNode:
			return conv.convertCreateIndex(node.ResolvedCreateIndexStmtNode)
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateConstantStmtNode:
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateTableStmtBaseNode:
			switch node := node.ResolvedCreateTableStmtBaseNode.Node.(type) {
			case *zetasql.AnyResolvedCreateTableStmtBaseProto_ResolvedCreateTableAsSelectStmtNode:
				return conv.convertCreateTableAs(node.ResolvedCreateTableAsSelectStmtNode)
			case *zetasql.AnyResolvedCreateTableStmtBaseProto_ResolvedCreateExternalTableStmtNode:
			case *zetasql.AnyResolvedCreateTableStmtBaseProto_ResolvedCreateTableStmtNode:
				return conv.convertCreateTable(node.ResolvedCreateTableStmtNode)
			}
			panic(node.ResolvedCreateTableStmtBaseNode.Node)
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateModelStmtNode:
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateViewBaseNode:
		case *zetasql.AnyResolvedCreateStatementProto_ResolvedCreateProcedureStmtNode:
		}
		panic(node.ResolvedCreateStatementNode.Node)
	case *zetasql.AnyResolvedStatementProto_ResolvedExportDataStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDefineTableStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDescribeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedShowStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedBeginStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCommitStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRollbackStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropStmtNode:
		return conv.convertDrop(node.ResolvedDropStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedInsertStmtNode:
		return conv.convertInsertStmt(node.ResolvedInsertStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedDeleteStmtNode:
		return conv.convertDeleteStmt(node.ResolvedDeleteStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedUpdateStmtNode:
		return conv.convertUpdateStmt(node.ResolvedUpdateStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedGrantOrRevokeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAlterTableSetOptionsStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRenameStmtNode:
		return conv.convertRename(node.ResolvedRenameStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateRowAccessPolicyStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropRowAccessPolicyStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropFunctionStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCallStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedImportStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedModuleStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateDatabaseStmtNode:
		return conv.convertCreateDatabase(node.ResolvedCreateDatabaseStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedAssertStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedMergeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAlterObjectStmtNode:
		switch node := node.ResolvedAlterObjectStmtNode.Node.(type) {
		case *zetasql.AnyResolvedAlterObjectStmtProto_ResolvedAlterRowAccessPolicyStmtNode:
		case *zetasql.AnyResolvedAlterObjectStmtProto_ResolvedAlterTableStmtNode:
			return conv.convertAlterTable(node.ResolvedAlterTableStmtNode)
		case *zetasql.AnyResolvedAlterObjectStmtProto_ResolvedAlterViewStmtNode:
		case *zetasql.AnyResolvedAlterObjectStmtProto_ResolvedAlterMaterializedViewStmtNode:
		case *zetasql.AnyResolvedAlterObjectStmtProto_ResolvedAlterDatabaseStmtNode:
		}
		panic(node.ResolvedAlterObjectStmtNode.Node)
	case *zetasql.AnyResolvedStatementProto_ResolvedSetTransactionStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropMaterializedViewStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedStartBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRunBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAbortBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedTruncateStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedExecuteImmediateStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAssignmentStmtNode:
	}
	panic(q.Node)
}

func (conv *converter) convertQueryStmt(q *zetasql.ResolvedQueryStmtProto) OperatorExpr {
	// OutputColumnsList is ignored because it doesn't impact the query plan
	return conv.convertAnyResolvedScan(q.Query)
}

func (conv *converter) convertAnyResolvedScan(q *zetasql.AnyResolvedScanProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedScanProto_ResolvedSingleRowScanNode:
		conv.checkColumns(node.ResolvedSingleRowScanNode.Parent.ColumnList)
		return conv.convertSingleRow(node.ResolvedSingleRowScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedTableScanNode:
		conv.checkColumns(node.ResolvedTableScanNode.Parent.ColumnList)
		return conv.convertTableScan(node.ResolvedTableScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedJoinScanNode:
		conv.checkColumns(node.ResolvedJoinScanNode.Parent.ColumnList)
		return conv.convertJoin(node.ResolvedJoinScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedArrayScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedFilterScanNode:
		conv.checkColumns(node.ResolvedFilterScanNode.Parent.ColumnList)
		return conv.convertFilter(node.ResolvedFilterScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedSetOperationScanNode:
		conv.checkColumns(node.ResolvedSetOperationScanNode.Parent.ColumnList)
		return conv.convertSetOperation(node.ResolvedSetOperationScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedOrderByScanNode:
		conv.checkColumns(node.ResolvedOrderByScanNode.Parent.ColumnList)
		return conv.convertOrderBy(node.ResolvedOrderByScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedLimitOffsetScanNode:
		conv.checkColumns(node.ResolvedLimitOffsetScanNode.Parent.ColumnList)
		return conv.convertLimitOffset(node.ResolvedLimitOffsetScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithRefScanNode:
		conv.checkColumns(node.ResolvedWithRefScanNode.Parent.ColumnList)
		return conv.convertWithRef(node.ResolvedWithRefScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedAnalyticScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedSampleScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedProjectScanNode:
		conv.checkColumns(node.ResolvedProjectScanNode.Parent.ColumnList)
		return conv.convertProject(node.ResolvedProjectScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithScanNode:
		conv.checkColumns(node.ResolvedWithScanNode.Parent.ColumnList)
		return conv.convertWith(node.ResolvedWithScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedTvfscanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedRelationArgumentScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedAggregateScanBaseNode:
		pick := node.ResolvedAggregateScanBaseNode.Node
		cast := pick.(*zetasql.AnyResolvedAggregateScanBaseProto_ResolvedAggregateScanNode)
		conv.checkColumns(cast.ResolvedAggregateScanNode.Parent.Parent.ColumnList)
		return conv.convertAggregate(cast.ResolvedAggregateScanNode)
	}
	panic(q.Node)
}

func (conv *converter) convertSingleRow(q *zetasql.ResolvedSingleRowScanProto) OperatorExpr {
	return makeExpr(LogicalGet{})
}

func (conv *converter) convertTableScan(q *zetasql.ResolvedTableScanProto) OperatorExpr {
	return makeExpr(LogicalGet{q})
}

func (conv *converter) convertJoin(q *zetasql.ResolvedJoinScanProto) OperatorExpr {
	left := conv.convertAnyResolvedScan(q.LeftScan)
	right := conv.convertAnyResolvedScan(q.RightScan)
	input := asJoin(q, left, right)
	if q.JoinExpr != nil {
		predicates := conv.convertPredicate(q.JoinExpr, &input)
		input = makeExpr(LogicalFilter{predicates}, input)
	}
	return input
}

func asJoin(q *zetasql.ResolvedJoinScanProto, left, right OperatorExpr) OperatorExpr {
	switch *q.JoinType {
	case zetasql.ResolvedJoinScanEnums_INNER:
		return makeExpr(LogicalJoin{InnerJoinType, nil, nil}, left, right)
	case zetasql.ResolvedJoinScanEnums_LEFT:
		return makeExpr(LogicalJoin{RightJoinType, nil, nil}, right, left)
	case zetasql.ResolvedJoinScanEnums_RIGHT:
		return makeExpr(LogicalJoin{RightJoinType, nil, nil}, left, right)
	case zetasql.ResolvedJoinScanEnums_FULL:
		return makeExpr(LogicalJoin{OuterJoinType, nil, nil}, left, right)
	default:
		panic(*q.JoinType)
	}
}

func (conv *converter) convertFilter(q *zetasql.ResolvedFilterScanProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.InputScan)
	filter := conv.convertPredicate(q.FilterExpr, &input)
	return makeExpr(LogicalFilter{filter}, input)
}

func (conv *converter) convertPredicate(predicate *zetasql.AnyResolvedExprProto, outer *OperatorExpr) []ScalarExpr {
	if predicate == nil {
		return nil
	}
	callBase, isCall := predicate.Node.(*zetasql.AnyResolvedExprProto_ResolvedFunctionCallBaseNode)
	if !isCall {
		return []ScalarExpr{conv.convertExpr(predicate, outer)}
	}
	callScalar, isScalar := callBase.ResolvedFunctionCallBaseNode.Node.(*zetasql.AnyResolvedFunctionCallBaseProto_ResolvedFunctionCallNode)
	if !isScalar {
		return []ScalarExpr{conv.convertExpr(predicate, outer)}
	}
	if *callScalar.ResolvedFunctionCallNode.Parent.Function.Name != "ZetaSQL:$and" {
		return []ScalarExpr{conv.convertExpr(predicate, outer)}
	}
	list := callScalar.ResolvedFunctionCallNode.Parent.ArgumentList
	and := make([]ScalarExpr, len(list))
	for i, e := range list {
		and[i] = conv.convertExpr(e, outer)
	}
	return and
}

func (conv *converter) convertSetOperation(q *zetasql.ResolvedSetOperationScanProto) OperatorExpr {
	var operation SetOp
	var distinct bool
	switch *q.OpType {
	case zetasql.ResolvedSetOperationScanEnums_UNION_ALL:
		operation, distinct = UnionOperation, false
	case zetasql.ResolvedSetOperationScanEnums_UNION_DISTINCT:
		operation, distinct = UnionOperation, true
	case zetasql.ResolvedSetOperationScanEnums_INTERSECT_ALL:
		operation, distinct = IntersectOperation, false
	case zetasql.ResolvedSetOperationScanEnums_INTERSECT_DISTINCT:
		// TODO return a not-supported error
		operation, distinct = IntersectOperation, true
	case zetasql.ResolvedSetOperationScanEnums_EXCEPT_ALL:
		operation, distinct = ExceptOperation, false
	case zetasql.ResolvedSetOperationScanEnums_EXCEPT_DISTINCT:
		operation, distinct = ExceptOperation, true
	}
	op := LogicalSetOperation{operation, distinct}
	// Note that this nests the operations backwards.
	// For example, `a U b U c` will be nested as (c (b a)).
	// This is important for `a EXCEPT b`, which needs to be nested as
	// (EXCEPT b a) so the build side is on the left.
	right := conv.convertAnyResolvedScan(q.InputItemList[0].Scan)
	for _, next := range q.InputItemList[1:] {
		left := conv.convertAnyResolvedScan(next.Scan)
		right = makeExpr(op, left, right)
	}
	return right
}

func (conv *converter) convertOrderBy(q *zetasql.ResolvedOrderByScanProto) OperatorExpr {
	var sort LogicalSort
	for _, item := range q.OrderByItemList {
		// TODO collation, nulls first/last/unspecified
		sort.OrderBy = append(sort.OrderBy, item.ColumnRef.Column)
		sort.Desc = append(sort.Desc, *item.IsDescending)
	}
	return makeExpr(sort, conv.convertAnyResolvedScan(q.InputScan))
}

func (conv *converter) convertLimitOffset(q *zetasql.ResolvedLimitOffsetScanProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.InputScan)
	limit := convertLimitOffsetLiteral(q.Limit)
	offset := convertLimitOffsetLiteral(q.Offset)
	return makeExpr(LogicalLimit{limit, offset}, input)
}

func convertLimitOffsetLiteral(i *zetasql.AnyResolvedExprProto) int {
	if i == nil {
		return 0
	}
	value := i.Node.(*zetasql.AnyResolvedExprProto_ResolvedLiteralNode).ResolvedLiteralNode.Value
	switch value := value.Value.Value.(type) {
	case *zetasql.ValueProto_Int32Value:
		return int(value.Int32Value)
	case *zetasql.ValueProto_Int64Value:
		return int(value.Int64Value)
	case *zetasql.ValueProto_Uint32Value:
		return int(value.Uint32Value)
	case *zetasql.ValueProto_Uint64Value:
		return int(value.Uint64Value)
	default:
		panic(value)
	}
}

func (conv *converter) convertProject(q *zetasql.ResolvedProjectScanProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.InputScan)
	if len(q.ExprList) == 0 {
		return input
	}
	computed := make(map[int64]ScalarExpr)
	for _, c := range q.ExprList {
		computed[*c.Column.ColumnId] = conv.convertExpr(c.Expr, &input)
	}
	var project LogicalProject
	for _, c := range q.Parent.ColumnList {
		if expr, ok := computed[*c.ColumnId]; ok {
			project.Compute = append(project.Compute, expr)
			project.As = append(project.As, c)
		}
	}
	return makeExpr(project, input)
}

func (conv *converter) convertWith(q *zetasql.ResolvedWithScanProto) OperatorExpr {
	result := conv.convertAnyResolvedScan(q.Query)
	for i := len(q.WithEntryList) - 1; i >= 0; i-- {
		with := q.WithEntryList[i]
		next := conv.convertAnyResolvedScan(with.WithSubquery)
		result = makeExpr(LogicalWith{*with.WithQueryName}, next, result)
	}
	return result
}

func (conv *converter) convertWithRef(q *zetasql.ResolvedWithRefScanProto) OperatorExpr {
	return makeExpr(LogicalGetWith{q})
}

func (conv *converter) convertAggregate(q *zetasql.ResolvedAggregateScanProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.Parent.InputScan)
	var project LogicalProject
	var aggregate LogicalAggregate
	for _, c := range q.Parent.GroupByList {
		project.Compute = append(project.Compute, conv.convertExpr(c.Expr, &input))
		project.As = append(project.As, c.Column)
		aggregate.GroupBy = append(aggregate.GroupBy, c.Column)
	}
	for i, c := range q.Parent.AggregateList {
		fnCall := c.Expr.Node.(*zetasql.AnyResolvedExprProto_ResolvedFunctionCallBaseNode).ResolvedFunctionCallBaseNode
		nonScalarFnCall := fnCall.Node.(*zetasql.AnyResolvedFunctionCallBaseProto_ResolvedNonScalarFunctionCallBaseNode).ResolvedNonScalarFunctionCallBaseNode
		aggFnCall := nonScalarFnCall.Node.(*zetasql.AnyResolvedNonScalarFunctionCallBaseProto_ResolvedAggregateFunctionCallNode).ResolvedAggregateFunctionCallNode
		aggregate.AggregateFns = append(aggregate.AggregateFns, parseBuiltInFn(*aggFnCall.Parent.Parent.Function.Name))
		aggregate.Distinct = append(aggregate.Distinct, *aggFnCall.Parent.Distinct)
		aggregate.IgnoreNulls = append(aggregate.IgnoreNulls, *aggFnCall.Parent.NullHandlingModifier == zetasql.ResolvedNonScalarFunctionCallBaseEnums_IGNORE_NULLS)
		aggregate.As = append(aggregate.As, c.Column)
		args := aggFnCall.Parent.Parent.ArgumentList
		// If aggregate function takes no args, append a no-arg function call and continue.
		// No projection is necessary.
		if len(args) == 0 {
			aggregate.Aggregate = append(aggregate.Aggregate, nil)
			continue
		}
		// If aggregate has a column references as its arg, add the column reference directly and continue.
		if expr, ok := args[0].Node.(*zetasql.AnyResolvedExprProto_ResolvedColumnRefNode); ok {
			column := expr.ResolvedColumnRefNode.Column
			aggregate.Aggregate = append(aggregate.Aggregate, column)
			continue
		}
		// Otherwise, generate a pseudo-column to hold the intermediate expression.
		scalar := conv.convertExpr(args[0], &input)
		column := conv.createColumn("$project", fmt.Sprintf("$agg%d", i+1))
		// TODO dedupe identical, inline-able sub-expressions
		project.Compute = append(project.Compute, scalar)
		project.As = append(project.As, column)
		aggregate.Aggregate = append(aggregate.Aggregate, column)
	}
	if len(project.Compute) == 0 {
		return makeExpr(aggregate, input)
	}
	return makeExpr(aggregate, makeExpr(project, input))
}

func (conv *converter) convertExprList(es []*zetasql.AnyResolvedExprProto, outer *OperatorExpr) []ScalarExpr {
	var outputs []ScalarExpr
	for _, e := range es {
		outputs = append(outputs, conv.convertExpr(e, outer))
	}
	return outputs
}

func (conv *converter) convertExpr(e *zetasql.AnyResolvedExprProto, outer *OperatorExpr) ScalarExpr {
	if e == nil {
		return nil
	}
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedExprProto_ResolvedLiteralNode:
		return conv.convertLiteral(node.ResolvedLiteralNode)
	case *zetasql.AnyResolvedExprProto_ResolvedParameterNode:
	case *zetasql.AnyResolvedExprProto_ResolvedExpressionColumnNode:
	case *zetasql.AnyResolvedExprProto_ResolvedColumnRefNode:
		return Column{node.ResolvedColumnRefNode.Column}
	case *zetasql.AnyResolvedExprProto_ResolvedFunctionCallBaseNode:
		return conv.convertFunctionCall(node.ResolvedFunctionCallBaseNode, outer)
	case *zetasql.AnyResolvedExprProto_ResolvedCastNode:
		return conv.convertCast(node.ResolvedCastNode, outer)
	case *zetasql.AnyResolvedExprProto_ResolvedMakeStructNode:
	case *zetasql.AnyResolvedExprProto_ResolvedMakeProtoNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetStructFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetProtoFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSubqueryExprNode:
		return conv.convertSubqueryExpr(node.ResolvedSubqueryExprNode, outer)
	case *zetasql.AnyResolvedExprProto_ResolvedDmldefaultNode:
	case *zetasql.AnyResolvedExprProto_ResolvedArgumentRefNode:
	case *zetasql.AnyResolvedExprProto_ResolvedConstantNode:
	case *zetasql.AnyResolvedExprProto_ResolvedReplaceFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSystemVariableNode:
	}
	panic(e.Node)
}

func (conv *converter) convertLiteral(e *zetasql.ResolvedLiteralProto) ScalarExpr {
	return Literal{goValue(e.Value.Value), TypeOf(e.Value.Type)}
}

func goValue(e *zetasql.ValueProto) interface{} {
	if e.Value == nil {
		return nil
	}
	switch node := e.Value.(type) {
	case *zetasql.ValueProto_Int32Value:
		return node.Int32Value
	case *zetasql.ValueProto_Int64Value:
		return node.Int64Value
	case *zetasql.ValueProto_Uint32Value:
		return node.Uint32Value
	case *zetasql.ValueProto_Uint64Value:
		return node.Uint64Value
	case *zetasql.ValueProto_BoolValue:
		return node.BoolValue
	case *zetasql.ValueProto_FloatValue:
		return node.FloatValue
	case *zetasql.ValueProto_DoubleValue:
		return node.DoubleValue
	case *zetasql.ValueProto_StringValue:
		return node.StringValue
	case *zetasql.ValueProto_BytesValue:
		return node.BytesValue
	case *zetasql.ValueProto_DateValue:
		return time.Date(1970, 1, int(node.DateValue+1), 0, 0, 0, 0, time.UTC)
	case *zetasql.ValueProto_EnumValue:
		return node.EnumValue
	case *zetasql.ValueProto_ArrayValue:
	case *zetasql.ValueProto_StructValue:
	case *zetasql.ValueProto_ProtoValue:
	case *zetasql.ValueProto_TimestampValue:
		t := node.TimestampValue
		return time.Unix(t.Seconds, int64(t.Nanos)).UTC()
	case *zetasql.ValueProto_DatetimeValue:
	case *zetasql.ValueProto_TimeValue:
	case *zetasql.ValueProto_GeographyValue:
	case *zetasql.ValueProto_NumericValue:
		return decodeDecimal(node.NumericValue)
	}
	panic(e.Value)
}

// NUMERIC values are written as integers in two's complement form. The
// original numeric value is scaled by 10^9 to get the integer. The scaled
// integer is written in little endian mode with the repeating most
// significant bytes suppressed. The most significant bit of the most
// significant byte in the written sequence of bytes represents the sign.
func decodeDecimal(bigEndian []byte) *big.Int {
	littleEndian := make([]byte, len(bigEndian))
	for i, b := range bigEndian {
		littleEndian[len(littleEndian)-1-i] = b
	}
	n := new(big.Int).SetBytes(littleEndian)
	if (littleEndian[0] & 0b10000000) != 0 {
		twoPowN := make([]byte, len(bigEndian)+1)
		twoPowN[0] = 0b00000001
		n.Sub(new(big.Int).SetBytes(twoPowN), n)
		n.Neg(n)
	}
	return n
}

func (conv *converter) convertFunctionCall(e *zetasql.AnyResolvedFunctionCallBaseProto, outer *OperatorExpr) ScalarExpr {
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedFunctionCallBaseProto_ResolvedFunctionCallNode:
		return conv.convertScalarFunctionCall(node.ResolvedFunctionCallNode, outer)
	}
	panic(e.Node)
}

func (conv *converter) convertScalarFunctionCall(e *zetasql.ResolvedFunctionCallProto, outer *OperatorExpr) ScalarExpr {
	fn := parseBuiltInFn(*e.Parent.Function.Name)
	args := conv.convertExprList(e.Parent.ArgumentList, outer)
	types := make([]tuple.Type, len(e.Parent.Signature.Argument))
	for i, t := range e.Parent.Signature.Argument {
		types[i] = TypeOf(t.Type)
	}
	returns := TypeOf(e.Parent.Signature.ReturnType.Type)
	return Call{fn, args, types, returns}
}

func (conv *converter) convertCast(e *zetasql.ResolvedCastProto, outer *OperatorExpr) ScalarExpr {
	value := conv.convertExpr(e.Expr, outer)
	from := value.Type()
	to := TypeOf(e.Parent.Type)
	return Cast{value, from, to}
}

func (conv *converter) convertSubqueryExpr(e *zetasql.ResolvedSubqueryExprProto, outer *OperatorExpr) ScalarExpr {
	switch *e.SubqueryType {
	case zetasql.ResolvedSubqueryExprEnums_SCALAR:
		corr := conv.convertAnyResolvedScan(e.Subquery)
		*outer = makeExpr(LogicalJoin{SingleJoinType, nil, nil}, corr, *outer)
		return Column{singleColumn(e.Subquery)}
	case zetasql.ResolvedSubqueryExprEnums_ARRAY:
		panic("TODO")
	case zetasql.ResolvedSubqueryExprEnums_EXISTS:
		mark := conv.createColumn("$mark", "$exists")
		corr := conv.convertAnyResolvedScan(e.Subquery)
		*outer = makeExpr(LogicalJoin{MarkJoinType, nil, mark}, corr, *outer)
		return Column{mark}
	case zetasql.ResolvedSubqueryExprEnums_IN:
		mark := conv.createColumn("$mark", "$in")
		corr := conv.convertAnyResolvedScan(e.Subquery)
		in := conv.convertExpr(e.InExpr, outer)
		sel := Column{singleColumn(e.Subquery)}
		args := []ScalarExpr{in, sel}
		types := []tuple.Type{tuple.Type{Kind: tuple.BOOL}, TypeOf(sel.Column.Type)}
		equals := Call{FN_EQUAL, args, types, tuple.Type{Kind: tuple.BOOL}}
		predicates := []ScalarExpr{equals}
		*outer = makeExpr(LogicalJoin{MarkJoinType, predicates, mark}, corr, *outer)
		return Column{mark}
	default:
		panic(*e.SubqueryType)
	}
}

func (conv *converter) createColumn(table, column string) *zetasql.ResolvedColumnProto {
	var id int64 // This will be assigned later
	var c zetasql.ResolvedColumnProto
	c.ColumnId = &id
	c.TableName = &table
	c.Name = &column
	conv.createdColumns = append(conv.createdColumns, &c)
	return &c
}

func singleColumn(q *zetasql.AnyResolvedScanProto) *zetasql.ResolvedColumnProto {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedScanProto_ResolvedSingleRowScanNode:
		return node.ResolvedSingleRowScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedTableScanNode:
		return node.ResolvedTableScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedJoinScanNode:
		return node.ResolvedJoinScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedArrayScanNode:
		return node.ResolvedArrayScanNode.ElementColumn
	case *zetasql.AnyResolvedScanProto_ResolvedFilterScanNode:
		return node.ResolvedFilterScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedSetOperationScanNode:
		return node.ResolvedSetOperationScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedOrderByScanNode:
		return node.ResolvedOrderByScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedLimitOffsetScanNode:
		return node.ResolvedLimitOffsetScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedWithRefScanNode:
		return node.ResolvedWithRefScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedAnalyticScanNode:
		return node.ResolvedAnalyticScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedSampleScanNode:
		return node.ResolvedSampleScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedProjectScanNode:
		return node.ResolvedProjectScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedWithScanNode:
		return node.ResolvedWithScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedTvfscanNode:
		return node.ResolvedTvfscanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedRelationArgumentScanNode:
		return node.ResolvedRelationArgumentScanNode.Parent.ColumnList[0]
	case *zetasql.AnyResolvedScanProto_ResolvedAggregateScanBaseNode:
		inner := node.ResolvedAggregateScanBaseNode.Node.(*zetasql.AnyResolvedAggregateScanBaseProto_ResolvedAggregateScanNode)
		return inner.ResolvedAggregateScanNode.Parent.Parent.ColumnList[0]
	}
	panic(q.Node)
}

func (conv *converter) convertInsertStmt(q *zetasql.ResolvedInsertStmtProto) OperatorExpr {
	if *q.InsertMode != zetasql.ResolvedInsertStmtEnums_OR_ERROR {
		panic("TODO alternative insert modes")
	}
	if q.AssertRowsModified != nil {
		panic("TODO assert_rows_modified")
	}
	if q.InsertColumnList == nil {
		panic("TODO nested insert")
	}
	var input OperatorExpr
	if q.Query != nil {
		input = conv.convertAnyResolvedScan(q.Query)
	} else {
		input = conv.convertRows(q)
	}
	return makeExpr(LogicalInsert{q.TableScan, q.InsertColumnList}, input)
}

func (conv *converter) convertRows(q *zetasql.ResolvedInsertStmtProto) OperatorExpr {
	input := makeExpr(LogicalGet{})
	rows := make([][]ScalarExpr, len(q.RowList))
	for i, row := range q.RowList {
		rows[i] = conv.convertRow(row, &input)
	}
	return makeExpr(LogicalValues{rows, q.InsertColumnList}, input)
}

func (conv *converter) convertRow(row *zetasql.ResolvedInsertRowProto, input *OperatorExpr) []ScalarExpr {
	values := make([]ScalarExpr, len(row.ValueList))
	for i, value := range row.ValueList {
		values[i] = conv.convertExpr(value.Value, input)
	}
	return values
}

func (conv *converter) convertUpdateStmt(q *zetasql.ResolvedUpdateStmtProto) OperatorExpr {
	if q.TableScan == nil {
		panic("TODO nested updates")
	}
	input := conv.convertTableScan(q.TableScan)
	if q.FromScan != nil {
		from := conv.convertAnyResolvedScan(q.FromScan)
		input = makeExpr(LogicalJoin{InnerJoinType, nil, nil}, input, from)
	}
	if q.WhereExpr != nil {
		where := conv.convertPredicate(q.WhereExpr, &input)
		input = makeExpr(LogicalFilter{where}, input)
	}
	var project LogicalProject
	var update LogicalUpdate
	for i, item := range q.UpdateItemList {
		// TODO structs, protos
		target := item.Target.Node.(*zetasql.AnyResolvedExprProto_ResolvedColumnRefNode).ResolvedColumnRefNode.Column
		update.Targets = append(update.Targets, target)
		if column, ok := item.SetValue.Value.Node.(*zetasql.AnyResolvedExprProto_ResolvedColumnRefNode); ok {
			update.Values = append(update.Values, column.ResolvedColumnRefNode.Column)
			continue
		}
		if _, setDefault := item.SetValue.Value.Node.(*zetasql.AnyResolvedExprProto_ResolvedDmldefaultNode); setDefault {
			update.Values = append(update.Values, nil)
			continue
		}
		scalar := conv.convertExpr(item.SetValue.Value, &input)
		intermediate := conv.createColumn("$update", fmt.Sprintf("$col%d", i+1))
		project.Compute = append(project.Compute, scalar)
		project.As = append(project.As, intermediate)
		update.Values = append(update.Values, intermediate)
	}
	if len(project.Compute) == 0 {
		return makeExpr(update, input)
	}
	return makeExpr(update, makeExpr(project, input))
}

func (conv *converter) convertRename(q *zetasql.ResolvedRenameStmtProto) OperatorExpr {
	var rename Rename
	rename.ObjectType = convertObjectType(*q.ObjectType)
	rename.From = q.OldNamePath
	rename.To = q.NewNamePath
	return makeExpr(LogicalDML{rename})
}

func (conv *converter) convertDeleteStmt(q *zetasql.ResolvedDeleteStmtProto) OperatorExpr {
	input := conv.convertTableScan(q.TableScan)
	predicates := conv.convertPredicate(q.WhereExpr, &input)
	return makeExpr(LogicalDelete{q.TableScan.Table}, makeExpr(LogicalFilter{predicates}, input))
}

func (conv *converter) convertCreateIndex(q *zetasql.ResolvedCreateIndexStmtProto) OperatorExpr {
	// TODO fail on unsupported options
	var index CreateIndex
	index.IndexName = q.Parent.NamePath
	index.TableName = q.TableNamePath
	if *q.IsUnique {
		panic("unique index is not supported")
	}
	for _, item := range q.IndexItemList {
		if *item.Descending {
			panic("descending index is not supported")
		}
		index.Columns = append(index.Columns, *item.ColumnRef.Column.Name)
	}
	return makeExpr(LogicalDML{index})
}

func (conv *converter) convertCreateTableAs(q *zetasql.ResolvedCreateTableAsSelectStmtProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.Query)
	var project LogicalProject
	for i := range q.OutputColumnList {
		project.Compute = append(project.Compute, Column{q.OutputColumnList[i].Column})
		project.As = append(project.As, q.Parent.ColumnDefinitionList[i].Column)
	}
	create := conv.convertCreateTableBase(q.Parent)
	return makeExpr(LogicalDML{create}, makeExpr(project, input))
}

func (conv *converter) convertCreateTable(q *zetasql.ResolvedCreateTableStmtProto) OperatorExpr {
	return makeExpr(LogicalDML{conv.convertCreateTableBase(q.Parent)})
}

func (conv *converter) convertCreateTableBase(q *zetasql.ResolvedCreateTableStmtBaseProto) CreateTable {
	// TODO fail on unsupported options
	var create CreateTable
	create.Name = q.Parent.NamePath
	create.Names, create.Schema = conv.convertColumnDefinitions(q.ColumnDefinitionList)
	if q.PrimaryKey != nil {
		for _, c := range q.PrimaryKey.ColumnOffsetList {
			create.PrimaryKey = append(create.PrimaryKey, int(c))
		}
	}
	indexOf := func(target *zetasql.ResolvedColumnProto) int {
		for i, candidate := range q.ColumnDefinitionList {
			if *candidate.Column.ColumnId == *target.ColumnId {
				return i
			}
		}
		panic(target)
	}
	for _, expr := range q.PartitionByList {
		// TODO fail if something other than column
		target := expr.Node.(*zetasql.AnyResolvedExprProto_ResolvedColumnRefNode).ResolvedColumnRefNode.Column
		create.PartitionBy = append(create.PartitionBy, indexOf(target))
	}
	for _, expr := range q.ClusterByList {
		// TODO fail if something other than column
		target := expr.Node.(*zetasql.AnyResolvedExprProto_ResolvedColumnRefNode).ResolvedColumnRefNode.Column
		create.ClusterBy = append(create.ClusterBy, indexOf(target))
	}
	if *q.Parent.CreateMode == zetasql.ResolvedCreateStatementEnums_CREATE_OR_REPLACE {
		create.ReplaceIfNotExists = true
	}
	return create
}

func (conv *converter) convertColumnDefinitions(cs []*zetasql.ResolvedColumnDefinitionProto) (names []tuple.Name, schema []tuple.Type) {
	names, schema = make([]tuple.Name, len(cs)), make([]tuple.Type, len(cs))
	for i, c := range cs {
		names[i], schema[i] = conv.convertColumnDefinition(c)
	}
	return
}
func (conv *converter) convertColumnDefinition(c *zetasql.ResolvedColumnDefinitionProto) (name tuple.Name, column tuple.Type) {
	return nameOf(*c.Name, c.Type), TypeOf(c.Type)
}
func nameOf(column string, t *zetasql.TypeProto) tuple.Name {
	switch *t.TypeKind {
	case zetasql.TypeKind_TYPE_STRUCT:
		return tuple.Name{Name: column, Struct: structName(t.StructType)}
	case zetasql.TypeKind_TYPE_ARRAY:
		return tuple.Name{Name: column, Array: arrayName(t.ArrayType)}
	default:
		return tuple.Name{Name: column}
	}
}
func structName(t *zetasql.StructTypeProto) []tuple.Name {
	columns := make([]tuple.Name, len(t.Field))
	for i, f := range t.Field {
		columns[i] = nameOf(*f.FieldName, f.FieldType)
	}
	return columns
}
func arrayName(t *zetasql.ArrayTypeProto) *tuple.Name {
	element := nameOf("", t.ElementType)
	return &element
}
func TypeOf(t *zetasql.TypeProto) tuple.Type {
	switch *t.TypeKind {
	case zetasql.TypeKind_TYPE_INT64:
		return tuple.Type{Kind: tuple.INT64}
	case zetasql.TypeKind_TYPE_BOOL:
		return tuple.Type{Kind: tuple.BOOL}
	case zetasql.TypeKind_TYPE_DOUBLE:
		return tuple.Type{Kind: tuple.DOUBLE}
	case zetasql.TypeKind_TYPE_STRING:
		return tuple.Type{Kind: tuple.STRING}
	case zetasql.TypeKind_TYPE_BYTES:
		return tuple.Type{Kind: tuple.BYTES}
	case zetasql.TypeKind_TYPE_DATE:
		return tuple.Type{Kind: tuple.DATE}
	case zetasql.TypeKind_TYPE_TIMESTAMP:
		return tuple.Type{Kind: tuple.TIMESTAMP}
	case zetasql.TypeKind_TYPE_ENUM:
		return tuple.Type{Kind: tuple.ENUM}
	case zetasql.TypeKind_TYPE_NUMERIC:
		return tuple.Type{Kind: tuple.NUMERIC}
	case zetasql.TypeKind_TYPE_STRUCT:
		return tuple.Type{Kind: tuple.STRUCT, Struct: structType(t.StructType)}
	case zetasql.TypeKind_TYPE_ARRAY:
		return tuple.Type{Kind: tuple.ARRAY, Array: arrayType(t.ArrayType)}
	default:
		panic(t.TypeKind)
	}
}
func structType(t *zetasql.StructTypeProto) []tuple.Type {
	columns := make([]tuple.Type, len(t.Field))
	for i, f := range t.Field {
		columns[i] = TypeOf(f.FieldType)
	}
	return columns
}
func arrayType(t *zetasql.ArrayTypeProto) *tuple.Type {
	element := TypeOf(t.ElementType)
	return &element
}

func (conv *converter) convertDrop(q *zetasql.ResolvedDropStmtProto) OperatorExpr {
	// TODO fail on unsupported options
	var drop Drop
	drop.ObjectType = convertObjectType(*q.ObjectType)
	drop.Name = q.NamePath
	drop.DoNothingIfNotExists = *q.IsIfExists
	return makeExpr(LogicalDML{drop})
}

func convertObjectType(name string) ObjectType {
	switch strings.ToLower(name) {
	case "database":
		return ObjectTypeDatabase
	case "table":
		return ObjectTypeTable
	case "index":
		return ObjectTypeIndex
	case "column":
		return ObjectTypeColumn
	default:
		panic(name)
	}
}

func (conv *converter) convertCreateDatabase(q *zetasql.ResolvedCreateDatabaseStmtProto) OperatorExpr {
	// TODO fail on unsupported options
	var create CreateDatabase
	create.Name = q.NamePath
	return makeExpr(LogicalDML{create})
}

func (conv *converter) convertAlterTable(q *zetasql.ResolvedAlterTableStmtProto) OperatorExpr {
	// TODO fail on unsupported options
	var alter AlterTable
	alter.Name = q.Parent.NamePath
	for _, action := range q.Parent.AlterActionList {
		alter.Actions = append(alter.Actions, conv.alterAction(action))
	}
	alter.DoNothingIfNotExists = *q.Parent.IsIfExists
	return makeExpr(LogicalDML{alter})
}

func (conv *converter) alterAction(action *zetasql.AnyResolvedAlterActionProto) AlterAction {
	switch node := action.Node.(type) {
	case *zetasql.AnyResolvedAlterActionProto_ResolvedSetOptionsActionNode:
	case *zetasql.AnyResolvedAlterActionProto_ResolvedAddColumnActionNode:
		var add AddColumn
		add.Name, add.Type = conv.convertColumnDefinition(node.ResolvedAddColumnActionNode.ColumnDefinition)
		add.DoNothingIfNotExists = *node.ResolvedAddColumnActionNode.IsIfNotExists
		return add
	case *zetasql.AnyResolvedAlterActionProto_ResolvedDropColumnActionNode:
		var drop DropColumn
		drop.Column = *node.ResolvedDropColumnActionNode.ColumnReference.Column.Name
		drop.DoNothingIfNotExists = *node.ResolvedDropColumnActionNode.IsIfExists
		return drop
	case *zetasql.AnyResolvedAlterActionProto_ResolvedGrantToActionNode:
	case *zetasql.AnyResolvedAlterActionProto_ResolvedFilterUsingActionNode:
	case *zetasql.AnyResolvedAlterActionProto_ResolvedRevokeFromActionNode:
	case *zetasql.AnyResolvedAlterActionProto_ResolvedRenameToActionNode:
	}
	panic(action.Node)
}
