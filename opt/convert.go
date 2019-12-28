package opt

import (
	"reflect"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Converter struct {
	withs map[string]OperatorExpr
}

func (conv *Converter) convertAnyStmt(q *zetasql.AnyResolvedStatementProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedStatementProto_ResolvedExplainStmtNode:
	case *zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode:
		return conv.convertQueryStmt(node.ResolvedQueryStmtNode)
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

func (conv *Converter) convertQueryStmt(q *zetasql.ResolvedQueryStmtProto) OperatorExpr {
	// OutputColumnsList is ignored because it doesn't impact the query plan
	return conv.convertAnyResolvedScan(q.Query)
}

func (conv *Converter) convertAnyResolvedScan(q *zetasql.AnyResolvedScanProto) OperatorExpr {
	switch node := q.Node.(type) {
	case *zetasql.AnyResolvedScanProto_ResolvedSingleRowScanNode:
		return makeExpr(LogicalGet{}, makeScope(node.ResolvedSingleRowScanNode.Parent.ColumnList...))
	case *zetasql.AnyResolvedScanProto_ResolvedTableScanNode:
		return makeExpr(LogicalGet{node.ResolvedTableScanNode, nil}, makeScope(node.ResolvedTableScanNode.Parent.ColumnList...))
	case *zetasql.AnyResolvedScanProto_ResolvedJoinScanNode:
		return conv.convertJoin(node.ResolvedJoinScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedArrayScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedFilterScanNode:
		return conv.convertFilter(node.ResolvedFilterScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedSetOperationScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedOrderByScanNode:
		return conv.convertOrderBy(node.ResolvedOrderByScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedLimitOffsetScanNode:
		return conv.convertLimitOffset(node.ResolvedLimitOffsetScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithRefScanNode:
		return conv.convertWithRef(node.ResolvedWithRefScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedAnalyticScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedSampleScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedProjectScanNode:
		return conv.convertProject(node.ResolvedProjectScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedWithScanNode:
		return conv.convertWith(node.ResolvedWithScanNode)
	case *zetasql.AnyResolvedScanProto_ResolvedTvfscanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedRelationArgumentScanNode:
	case *zetasql.AnyResolvedScanProto_ResolvedAggregateScanBaseNode:
		pick := node.ResolvedAggregateScanBaseNode.Node
		cast := pick.(*zetasql.AnyResolvedAggregateScanBaseProto_ResolvedAggregateScanNode)
		return conv.convertAggregate(cast.ResolvedAggregateScanNode)
	}
	panic(reflect.TypeOf(q.Node))
}

func (conv *Converter) convertJoin(q *zetasql.ResolvedJoinScanProto) OperatorExpr {
	left := conv.convertAnyResolvedScan(q.LeftScan)
	right := conv.convertAnyResolvedScan(q.RightScan)
	join := makeExpr(LogicalJoin{asJoinType(*q.JoinType), nil}, makeScope(q.Parent.ColumnList...), left, right)
	predicates := conv.convertPredicate(q.JoinExpr)
	if q.JoinExpr != nil {
		join = makeExpr(LogicalFilter{predicates}, makeScope(q.Parent.ColumnList...), join)
	}
	return join
}

func asJoinType(t zetasql.ResolvedJoinScanEnums_JoinType) JoinType {
	switch t {
	case zetasql.ResolvedJoinScanEnums_INNER:
		return InnerJoinType
	case zetasql.ResolvedJoinScanEnums_LEFT:
		return LeftJoinType
	case zetasql.ResolvedJoinScanEnums_RIGHT:
		return RightJoinType
	case zetasql.ResolvedJoinScanEnums_FULL:
		return OuterJoinType
	default:
		panic(t)
	}
}

func (conv *Converter) convertFilter(q *zetasql.ResolvedFilterScanProto) OperatorExpr {
	filter := conv.convertPredicate(q.FilterExpr)
	input := conv.convertAnyResolvedScan(q.InputScan)
	return makeExpr(LogicalFilter{filter}, makeScope(q.Parent.ColumnList...), input)
}

func (conv *Converter) convertPredicate(predicate *zetasql.AnyResolvedExprProto) []ScalarExpr {
	if predicate == nil {
		return nil
	}
	callBase, isCall := predicate.Node.(*zetasql.AnyResolvedExprProto_ResolvedFunctionCallBaseNode)
	if !isCall {
		return []ScalarExpr{conv.convertExpr(predicate)}
	}
	callScalar, isScalar := callBase.ResolvedFunctionCallBaseNode.Node.(*zetasql.AnyResolvedFunctionCallBaseProto_ResolvedFunctionCallNode)
	if !isScalar {
		return []ScalarExpr{conv.convertExpr(predicate)}
	}
	if *callScalar.ResolvedFunctionCallNode.Parent.Function.Name != "ZetaSQL:$and" {
		return []ScalarExpr{conv.convertExpr(predicate)}
	}
	list := callScalar.ResolvedFunctionCallNode.Parent.ArgumentList
	and := make([]ScalarExpr, len(list))
	for i, e := range list {
		and[i] = conv.convertExpr(e)
	}
	return and
}

func (conv *Converter) convertOrderBy(q *zetasql.ResolvedOrderByScanProto) OperatorExpr {
	order := conv.convertOrderByList(q.OrderByItemList)
	input := conv.convertAnyResolvedScan(q.InputScan)
	sort := makeExpr(LogicalSort{order}, makeScope(q.Parent.ColumnList...), input)
	outputs := conv.convertColumnList(q.Parent.ColumnList)
	return makeExpr(LogicalProject{outputs}, makeScope(q.Parent.ColumnList...), sort)
}

func (conv *Converter) convertOrderByList(os []*zetasql.ResolvedOrderByItemProto) []OrderBy {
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

func (conv *Converter) convertColumnList(cs []*zetasql.ResolvedColumnProto) []Select {
	outputs := make([]Select, len(cs))
	for i, c := range cs {
		outputs[i] = Select{nil, c}
	}
	return outputs
}

func (conv *Converter) convertComputedColumnList(cs []*zetasql.ResolvedComputedColumnProto) []Select {
	projects := make([]Select, len(cs))
	for i, c := range cs {
		projects[i] = Select{
			Expr:   conv.convertExpr(c.Expr),
			Column: c.Column,
		}
	}
	return projects
}

func (conv *Converter) convertLimitOffset(q *zetasql.ResolvedLimitOffsetScanProto) OperatorExpr {
	limit := conv.convertExpr(q.Limit)
	offset := conv.convertExpr(q.Offset)
	if offset == nil {
		offset = Literal{0}
	}
	input := conv.convertAnyResolvedScan(q.InputScan)
	return makeExpr(LogicalLimit{limit, offset}, makeScope(q.Parent.ColumnList...), input)
}

func (conv *Converter) convertProject(q *zetasql.ResolvedProjectScanProto) OperatorExpr {
	computed := make(map[int64]ScalarExpr)
	for _, c := range q.ExprList {
		computed[*c.Column.ColumnId] = conv.convertExpr(c.Expr)
	}
	outputs := make([]Select, len(q.Parent.ColumnList))
	for i, c := range q.Parent.ColumnList {
		outputs[i] = Select{computed[*c.ColumnId], c}
	}
	input := conv.convertAnyResolvedScan(q.InputScan)
	return makeExpr(LogicalProject{outputs}, makeScope(q.Parent.ColumnList...), input)
}

func (conv *Converter) convertWith(q *zetasql.ResolvedWithScanProto) OperatorExpr {
	if conv.withs == nil {
		conv.withs = make(map[string]OperatorExpr)
	}
	for _, with := range q.WithEntryList {
		conv.withs[*with.WithQueryName] = conv.convertAnyResolvedScan(with.WithSubquery)
	}
	return conv.convertAnyResolvedScan(q.Query)
}

func (conv *Converter) convertWithRef(q *zetasql.ResolvedWithRefScanProto) OperatorExpr {
	return conv.withs[*q.WithQueryName]
}

func (conv *Converter) convertAggregate(q *zetasql.ResolvedAggregateScanProto) OperatorExpr {
	input := conv.convertAnyResolvedScan(q.Parent.InputScan)
	groupBy := conv.convertComputedColumnList(q.Parent.GroupByList)
	aggregate := conv.convertComputedColumnList(q.Parent.AggregateList)
	return makeExpr(LogicalAggregate{groupBy, aggregate}, makeScope(q.Parent.Parent.ColumnList...), input)
}

func (conv *Converter) convertExprList(es []*zetasql.AnyResolvedExprProto) []ScalarExpr {
	var outputs []ScalarExpr
	for _, e := range es {
		outputs = append(outputs, conv.convertExpr(e))
	}
	return outputs
}

func (conv *Converter) convertExpr(e *zetasql.AnyResolvedExprProto) ScalarExpr {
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
		return conv.convertFunctionCall(node.ResolvedFunctionCallBaseNode)
	case *zetasql.AnyResolvedExprProto_ResolvedCastNode:
	case *zetasql.AnyResolvedExprProto_ResolvedMakeStructNode:
	case *zetasql.AnyResolvedExprProto_ResolvedMakeProtoNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetStructFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedGetProtoFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSubqueryExprNode:
		return conv.convertSubqueryExpr(node.ResolvedSubqueryExprNode)
	case *zetasql.AnyResolvedExprProto_ResolvedDmldefaultNode:
	case *zetasql.AnyResolvedExprProto_ResolvedArgumentRefNode:
	case *zetasql.AnyResolvedExprProto_ResolvedConstantNode:
	case *zetasql.AnyResolvedExprProto_ResolvedReplaceFieldNode:
	case *zetasql.AnyResolvedExprProto_ResolvedSystemVariableNode:
	}
	panic(reflect.TypeOf(e.Node))
}

func (conv *Converter) convertLiteral(e *zetasql.ResolvedLiteralProto) ScalarExpr {
	switch node := e.Value.Value.Value.(type) {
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
	panic(reflect.TypeOf(e.Value.Value.Value))
}

func (conv *Converter) convertFunctionCall(e *zetasql.AnyResolvedFunctionCallBaseProto) ScalarExpr {
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedFunctionCallBaseProto_ResolvedFunctionCallNode:
		return conv.convertScalarFunctionCall(node.ResolvedFunctionCallNode)
	case *zetasql.AnyResolvedFunctionCallBaseProto_ResolvedNonScalarFunctionCallBaseNode:
		return conv.convertNonScalarFunctionCall(node.ResolvedNonScalarFunctionCallBaseNode)
	}
	panic(reflect.TypeOf(e.Node))
}

func (conv *Converter) convertScalarFunctionCall(e *zetasql.ResolvedFunctionCallProto) ScalarExpr {
	return CallFn{e.Parent.Function, conv.convertExprList(e.Parent.ArgumentList)}
}

func (conv *Converter) convertNonScalarFunctionCall(e *zetasql.AnyResolvedNonScalarFunctionCallBaseProto) ScalarExpr {
	switch node := e.Node.(type) {
	case *zetasql.AnyResolvedNonScalarFunctionCallBaseProto_ResolvedAggregateFunctionCallNode:
		return conv.convertAggregateFunctionCall(node.ResolvedAggregateFunctionCallNode)
	case *zetasql.AnyResolvedNonScalarFunctionCallBaseProto_ResolvedAnalyticFunctionCallNode:
	}
	panic(reflect.TypeOf(e.Node))
}

func (conv *Converter) convertAggregateFunctionCall(e *zetasql.ResolvedAggregateFunctionCallProto) ScalarExpr {
	// TODO distinct, having {max/min}, order by, limit
	return CallAggregateFn{e.Parent.Parent.Function, conv.convertExprList(e.Parent.Parent.ArgumentList)}
}

func (conv *Converter) convertSubqueryExpr(e *zetasql.ResolvedSubqueryExprProto) ScalarExpr {
	ty := subqueryType(e.SubqueryType)
	input := conv.convertAnyResolvedScan(e.Subquery)
	params := make([]*zetasql.ResolvedColumnProto, len(e.ParameterList))
	for i, p := range e.ParameterList {
		params[i] = p.Column
	}
	return Subquery{ty, conv.convertExpr(e.InExpr), params, input}
}

func subqueryType(t *zetasql.ResolvedSubqueryExprEnums_SubqueryType) SubqueryType {
	switch *t {
	case zetasql.ResolvedSubqueryExprEnums_SCALAR:
		return SubqueryScalar
	case zetasql.ResolvedSubqueryExprEnums_ARRAY:
		return SubqueryArray
	case zetasql.ResolvedSubqueryExprEnums_EXISTS:
		return SubqueryExists
	case zetasql.ResolvedSubqueryExprEnums_IN:
		return SubqueryIn
	default:
		panic(*t)
	}
}

func (conv *Converter) convertType(t *zetasql.TypeProto) reflect.Type {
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
