package opt

import (
	"reflect"

	"github.com/georgewfraser/calvinist/zetasql"
)

func convertAnyStmt(q *zetasql.AnyResolvedStatementProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedStatementProto_ResolvedExplainStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode:
		return convertQueryStmt(node.ResolvedQueryStmtNode)
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateStatementNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedExportDataStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDefineTableStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDescribeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedShowStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedBeginStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCommitStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRollbackStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedInsertStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDeleteStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedUpdateStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedGrantOrRevokeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAlterTableSetOptionsStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRenameStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateRowAccessPolicyStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropRowAccessPolicyStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropFunctionStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCallStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedImportStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedModuleStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedCreateDatabaseStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAssertStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedMergeStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAlterObjectStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedSetTransactionStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedDropMaterializedViewStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedStartBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedRunBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAbortBatchStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedTruncateStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedExecuteImmediateStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedAssignmentStmtNode:
	}
	panic(reflect.TypeOf(q.Node))
}

func convertQueryStmt(q *zetasql.ResolvedQueryStmtProto) OperatorExpr {
	// OutputColumnsList is ignored because it doesn't impact the query plan
	return convertResolvedScan(q.Query)
}

func convertResolvedScan(q *zetasql.AnyResolvedScanProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedScanProto_ResolvedSingleRowScanNode:
		return expr(LogicalGet{})
	case *zetasql.AnyResolvedScanProto_ResolvedTableScanNode:
		return expr(LogicalGet{node.ResolvedTableScanNode.Table})
	case *zetasql.AnyResolvedScanProto_ResolvedJoinScanNode:
		return convertJoin(node.ResolvedJoinScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedArrayScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedFilterScanNode:
		return expr(LogicalFilter{convertExpr(node.ResolvedFilterScanNode.FilterExpr)}, convertResolvedScan(node.ResolvedFilterScanNode.InputScan))
	case *zetasql.AnyResolvedScanProto_ResolvedSetOperationScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedOrderByScanNode:
		return convertOrderBy(node.ResolvedOrderByScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedLimitOffsetScanNode:
		return convertLimitOffset(node.ResolvedLimitOffsetScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithRefScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedAnalyticScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedSampleScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedProjectScanNode:
		return convertProjectScan(node.ResolvedProjectScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedTvfscanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedRelationArgumentScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedAggregateScanBaseNode:
	}
	panic(reflect.TypeOf(q.Node))
}

func convertOrderBy(q *zetasql.ResolvedOrderByScanProto) OperatorExpr {
	order := convertOrderByList(q.OrderByItemList)
	input := convertResolvedScan(q.InputScan)
	sort := expr(LogicalSort{order}, input)
	outputs := convertColumnList(q.Parent.ColumnList)
	return expr(LogicalProjection{outputs}, sort)
}

func convertOrderByList(os []*zetasql.ResolvedOrderByItemProto) []OrderBy {
	es := make([]OrderBy, len(os))
	for i, o := range os {
		// TODO collation, nulls first/last/unspecified
		es[i] = OrderBy{
			Column: o.ColumnRef.Column,
			Desc:   *o.IsDescending,
		}
	}
	return es
}

func convertLimitOffset(q *zetasql.ResolvedLimitOffsetScanProto) OperatorExpr {
	limit := convertExpr(q.Limit)
	offset := convertExpr(q.Offset)
	if offset == nil {
		offset = Literal{0}
	}
	input := convertResolvedScan(q.InputScan)
	return expr(LogicalLimit{limit, offset}, input)
}

func convertProjectScan(q *zetasql.ResolvedProjectScanProto) OperatorExpr {
	computed := make(map[int64]ScalarExpr)
	for _, c := range q.ExprList {
		computed[*c.Column.ColumnId] = convertExpr(c.Expr)
	}
	outputs := make([]Project, len(q.Parent.ColumnList))
	for i, c := range q.Parent.ColumnList {
		outputs[i] = Project{computed[*c.ColumnId], c}
	}
	input := convertResolvedScan(q.InputScan)
	return expr(LogicalProjection{outputs}, input)
}

func convertColumnList(cs []*zetasql.ResolvedColumnProto) []Project {
	outputs := make([]Project, len(cs))
	for i, c := range cs {
		outputs[i] = Project{nil, c}
	}
	return outputs
}

func convertJoin(q *zetasql.ResolvedJoinScanProto) OperatorExpr {
	left := convertResolvedScan(q.LeftScan)
	right := convertResolvedScan(q.RightScan)
	join := expr(createCrossJoin(*q.JoinType), left, right)
	if q.JoinExpr != nil {
		join = expr(LogicalFilter{convertExpr(q.JoinExpr)}, join)
	}
	return join
}

func createCrossJoin(t zetasql.ResolvedJoinScanEnums_JoinType) Operator {
	switch t {
	case zetasql.ResolvedJoinScanEnums_INNER:
		return LogicalInnerJoin{}
	case zetasql.ResolvedJoinScanEnums_LEFT:
		return LogicalLeftJoin{}
	case zetasql.ResolvedJoinScanEnums_RIGHT:
		return LogicalRightJoin{}
	case zetasql.ResolvedJoinScanEnums_FULL:
		return LogicalOuterJoin{}
	default:
		panic(t)
	}
}

func convertExprList(es []*zetasql.AnyResolvedExprProto) []ScalarExpr {
	var outputs []ScalarExpr
	for _, e := range es {
		outputs = append(outputs, convertExpr(e))
	}
	return outputs
}

func convertExpr(e *zetasql.AnyResolvedExprProto) ScalarExpr {
	if e == nil {
		return nil
	}
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedExprProto_ResolvedLiteralNode:
		return convertLiteral(node.ResolvedLiteralNode)
	case *zetasql.AnyResolvedExprProto_ResolvedParameterNode:
	case *zetasql.AnyResolvedExprProto_ResolvedExpressionColumnNode:
	case *zetasql.AnyResolvedExprProto_ResolvedColumnRefNode:
		return Column{node.ResolvedColumnRefNode.Column}
	case *zetasql.AnyResolvedExprProto_ResolvedFunctionCallBaseNode:
		return convertFunctionCall(node.ResolvedFunctionCallBaseNode)
	case *zetasql.AnyResolvedExprProto_ResolvedCastNode:
	case *zetasql.AnyResolvedExprProto_ResolvedMakeStructNode:
	case *zetasql.AnyResolvedExprProto_ResolvedMakeProtoNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetStructFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetProtoFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSubqueryExprNode:
	case *zetasql.AnyResolvedExprProto_ResolvedDmldefaultNode:
	case *zetasql.AnyResolvedExprProto_ResolvedArgumentRefNode:
	case *zetasql.AnyResolvedExprProto_ResolvedConstantNode:
	case *zetasql.AnyResolvedExprProto_ResolvedReplaceFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSystemVariableNode:
	}
	panic(reflect.TypeOf(e.Node))
}

func convertFunctionCall(e *zetasql.AnyResolvedFunctionCallBaseProto) ScalarExpr {
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedFunctionCallBaseProto_ResolvedFunctionCallNode:
		return convertScalarFunctionCall(node.ResolvedFunctionCallNode)
	case *zetasql.AnyResolvedFunctionCallBaseProto_ResolvedNonScalarFunctionCallBaseNode:
		return convertNonScalarFunctionCall(node.ResolvedNonScalarFunctionCallBaseNode)
	}
	panic(reflect.TypeOf(e.Node))
}

func convertScalarFunctionCall(e *zetasql.ResolvedFunctionCallProto) ScalarExpr {
	return CallFn{e.Parent.Function, convertExprList(e.Parent.ArgumentList)}
}

func convertNonScalarFunctionCall(e *zetasql.AnyResolvedNonScalarFunctionCallBaseProto) ScalarExpr {
	// switch node := e.Node.(type) {
	// case *zetasql.AnyResolvedNonScalarFunctionCallBaseProto_ResolvedAggregateFunctionCallNode:
	// case *zetasql.AnyResolvedNonScalarFunctionCallBaseProto_ResolvedAnalyticFunctionCallNode:
	// }
	panic("TODO")
}

func convertLiteral(e *zetasql.ResolvedLiteralProto) ScalarExpr {
	return convertValue(e.Value.Value)
}

func convertValue(e *zetasql.ValueProto) ScalarExpr {
	switch node := e.Value.(type) {
	case *zetasql.ValueProto_Int32Value:
		return Literal{node.Int32Value}
	case *zetasql.ValueProto_Int64Value:
		return Literal{node.Int64Value}
	case *zetasql.ValueProto_Uint32Value:
		return Literal{node.Uint32Value}
	case *zetasql.ValueProto_Uint64Value:
		return Literal{node.Uint64Value}
	case *zetasql.ValueProto_BoolValue:
		return Literal{node.BoolValue}
	case *zetasql.ValueProto_FloatValue:
		return Literal{node.FloatValue}
	case *zetasql.ValueProto_DoubleValue:
		return Literal{node.DoubleValue}
	case *zetasql.ValueProto_StringValue:
		return Literal{node.StringValue}
	case *zetasql.ValueProto_BytesValue:
		return Literal{node.BytesValue}
	case *zetasql.ValueProto_DateValue:
	case *zetasql.ValueProto_EnumValue:
	case *zetasql.ValueProto_ArrayValue:
	case *zetasql.ValueProto_StructValue:
	case *zetasql.ValueProto_ProtoValue:
	case *zetasql.ValueProto_TimestampValue:
	case *zetasql.ValueProto_DatetimeValue:
	case *zetasql.ValueProto_TimeValue:
	case *zetasql.ValueProto_GeographyValue:
	case *zetasql.ValueProto_NumericValue:
	}
	panic(reflect.TypeOf(e.Value))
}

func convertType(t *zetasql.TypeProto) reflect.Type {
	switch *t.TypeKind {
	case zetasql.TypeKind_TYPE_INT32:
		return reflect.TypeOf(new(int32))
	case zetasql.TypeKind_TYPE_INT64:
		return reflect.TypeOf(new(int64))
	case zetasql.TypeKind_TYPE_UINT32:
		return reflect.TypeOf(new(uint32))
	case zetasql.TypeKind_TYPE_UINT64:
		return reflect.TypeOf(new(uint64))
	case zetasql.TypeKind_TYPE_BOOL:
		return reflect.TypeOf(new(bool))
	case zetasql.TypeKind_TYPE_FLOAT:
		return reflect.TypeOf(new(float32))
	case zetasql.TypeKind_TYPE_DOUBLE:
		return reflect.TypeOf(new(float64))
	case zetasql.TypeKind_TYPE_STRING:
		return reflect.TypeOf(new(string))
	case zetasql.TypeKind_TYPE_BYTES:
	case zetasql.TypeKind_TYPE_DATE:
	case zetasql.TypeKind_TYPE_TIMESTAMP:
	case zetasql.TypeKind_TYPE_ENUM:
	case zetasql.TypeKind_TYPE_ARRAY:
	case zetasql.TypeKind_TYPE_STRUCT:
	case zetasql.TypeKind_TYPE_PROTO:
	case zetasql.TypeKind_TYPE_TIME:
	case zetasql.TypeKind_TYPE_DATETIME:
	case zetasql.TypeKind_TYPE_GEOGRAPHY:
	case zetasql.TypeKind_TYPE_NUMERIC:
	}
	panic(t.String())
}
