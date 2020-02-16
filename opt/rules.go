package opt

import (
	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zetasql"
)

type ruleMask uint64
type rule uint64

const (
	// Bottom-up rewrite rules
	rulePullFilterThroughJoin rule = 1 << iota
	rulePullFilterThroughProject
	rulePullFilterThroughAggregate
	ruleRemoveSingleJoin
	// Top-down rewrite rules
	rulePushExplicitFilterThroughJoin
	rulePushImplicitFilterThroughJoin
	rulePushFilterThroughProject
	ruleCombineConsecutiveFilters
	ruleCombineConsecutiveProjects
	// Rewrite rules
	rulePushImplicitFilterThroughNestedLoop
	ruleMarkJoinToSemiJoin
	ruleLogicalInnerJoinCommutivity
	ruleLogicalInnerJoinAssociativity
	// Implementation rules
	ruleLogicalGetToTableFreeScan
	ruleLogicalGetToSeqScan
	ruleLogicalGetToIndexScan
	ruleLogicalFilterToFilter
	ruleLogicalProjectToProject
	ruleLogicalJoinToNestedLoop
	ruleLogicalJoinToIndexLoop
	ruleLogicalJoinToHashJoin
	ruleLogicalAggregateToAggregateType
	ruleLogicalLimitToLimitType
	ruleLogicalSortToSortType
	ruleLogicalSetOperationToSetOperation
	ruleLogicalWithToCreateTempTable
	ruleLogicalGetWithToGetTempTable
	ruleLogicalInsertToInsert
	ruleLogicalValuesToValues
	ruleLogicalUpdateToUpdate
	ruleLogicalDeleteToDelete
	ruleLogicalDMLToExecuteDML
	ruleLogicalDMLToCreateTableAs
)

var bottomUpRules = []rule{
	rulePullFilterThroughJoin,
	rulePullFilterThroughProject,
	rulePullFilterThroughAggregate,
	ruleRemoveSingleJoin,
}

var topDownRules = []rule{
	rulePushExplicitFilterThroughJoin,
	rulePushImplicitFilterThroughJoin,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
}

var optimizationRules = []rule{
	ruleRemoveSingleJoin,
	rulePushExplicitFilterThroughJoin,
	rulePushImplicitFilterThroughJoin,
	rulePushImplicitFilterThroughNestedLoop,
	ruleMarkJoinToSemiJoin,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
	ruleLogicalInnerJoinCommutivity,
	ruleLogicalInnerJoinAssociativity,
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalGetToIndexScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToIndexLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
	ruleLogicalWithToCreateTempTable,
	ruleLogicalGetWithToGetTempTable,
	ruleLogicalInsertToInsert,
	ruleLogicalValuesToValues,
	ruleLogicalUpdateToUpdate,
	ruleLogicalDeleteToDelete,
	ruleLogicalDMLToExecuteDML,
	ruleLogicalDMLToCreateTableAs,
}

var implementationRules = []rule{
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalGetToIndexScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToIndexLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
	ruleLogicalWithToCreateTempTable,
	ruleLogicalGetWithToGetTempTable,
	ruleLogicalInsertToInsert,
	ruleLogicalValuesToValues,
	ruleLogicalUpdateToUpdate,
	ruleLogicalDeleteToDelete,
	ruleLogicalDMLToExecuteDML,
	ruleLogicalDMLToCreateTableAs,
}

func makeRuleMask(rs ...rule) ruleMask {
	var mask ruleMask
	for _, r := range rs {
		mask |= ruleMask(r)
	}
	return mask
}

var implementationRulesMask = makeRuleMask(implementationRules...)

func (b *ruleMask) set(flag rule)      { *b = *b | ruleMask(flag) }
func (b *ruleMask) clear(flag rule)    { *b = *b &^ ruleMask(flag) }
func (b *ruleMask) toggle(flag rule)   { *b = *b ^ ruleMask(flag) }
func (b *ruleMask) has(flag rule) bool { return *b&ruleMask(flag) != 0 }

func (r rule) pattern() pattern {
	switch r {
	case rulePullFilterThroughJoin:
		return makePattern(LogicalJoinType, makePattern(LogicalFilterType, makePattern(LeafType)), makePattern(LeafType))
	case rulePullFilterThroughProject:
		return makePattern(LogicalProjectType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePullFilterThroughAggregate:
		return makePattern(LogicalAggregateType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case ruleRemoveSingleJoin:
		return makePattern(LogicalJoinType, makePattern(LogicalProjectType, makePattern(LogicalGetType)), makePattern(LeafType))
	case rulePushExplicitFilterThroughJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case rulePushFilterThroughProject:
		return makePattern(LogicalFilterType, makePattern(LogicalProjectType, makePattern(LeafType)))
	case ruleCombineConsecutiveFilters:
		return makePattern(LogicalFilterType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case ruleCombineConsecutiveProjects:
		return makePattern(LogicalProjectType, makePattern(LogicalProjectType, makePattern(LeafType)))
	case rulePushImplicitFilterThroughNestedLoop:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleMarkJoinToSemiJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalInnerJoinCommutivity:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalInnerJoinAssociativity:
		return makePattern(LogicalJoinType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)), makePattern(LeafType))
	case ruleLogicalGetToTableFreeScan, ruleLogicalGetToSeqScan:
		return makePattern(LogicalGetType)
	case ruleLogicalGetToIndexScan:
		return makePattern(LogicalFilterType, makePattern(LogicalGetType))
	case ruleLogicalFilterToFilter:
		return makePattern(LogicalFilterType, makePattern(LeafType))
	case ruleLogicalProjectToProject:
		return makePattern(LogicalProjectType, makePattern(LeafType))
	case ruleLogicalJoinToNestedLoop:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalJoinToIndexLoop:
		return makePattern(LogicalJoinType, makePattern(LogicalGetType), makePattern(LeafType))
	case ruleLogicalJoinToHashJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalAggregateToAggregateType:
		return makePattern(LogicalAggregateType, makePattern(LeafType))
	case ruleLogicalLimitToLimitType:
		return makePattern(LogicalLimitType, makePattern(LeafType))
	case ruleLogicalSortToSortType:
		return makePattern(LogicalSortType, makePattern(LeafType))
	case ruleLogicalSetOperationToSetOperation:
		return makePattern(LogicalSetOperationType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalWithToCreateTempTable:
		return makePattern(LogicalWithType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalGetWithToGetTempTable:
		return makePattern(LogicalGetWithType)
	case ruleLogicalInsertToInsert:
		return makePattern(LogicalInsertType, makePattern(LeafType))
	case ruleLogicalValuesToValues:
		return makePattern(LogicalValuesType, makePattern(LeafType))
	case ruleLogicalUpdateToUpdate:
		return makePattern(LogicalUpdateType, makePattern(LeafType))
	case ruleLogicalDeleteToDelete:
		return makePattern(LogicalDeleteType, makePattern(LeafType))
	case ruleLogicalDMLToExecuteDML:
		return makePattern(LogicalDMLType)
	case ruleLogicalDMLToCreateTableAs:
		return makePattern(LogicalDMLType, makePattern(LeafType))
	default:
		panic(r)
	}
}
func (r rule) outputIsPhysical() bool {
	return implementationRulesMask.has(r)
}
func (r rule) promise(opt *optimizer) int {
	if r.outputIsPhysical() {
		return 2
	}
	return 1
}

func (r rule) condition(op OperatorExpr, cat meta.Catalog) bool {
	switch r {
	case rulePushImplicitFilterThroughJoin:
		return len(op.Op.(LogicalJoin).Predicates) > 0
	case rulePushImplicitFilterThroughNestedLoop:
		return false // TODO add back but enforce parent must be nested loop
		// return len(op.Op.(LogicalJoin).Predicates) > 0
	case ruleRemoveSingleJoin:
		// If left side of single-join is (Project (Get)), it is always guaranteed to produce one row.
		join := op.Op.(LogicalJoin)
		if join.JoinType != SingleJoinType {
			return false
		}
		left := op.Inputs[0].Inputs[0].Op.(LogicalGet)
		return left.Table == nil
	case ruleMarkJoinToSemiJoin:
		join := op.Op.(LogicalJoin)
		return join.JoinType == MarkJoinType && (isSemiJoin(join) || isAntiJoin(join))
	case ruleLogicalInnerJoinCommutivity:
		return op.Op.(LogicalJoin).JoinType == InnerJoinType
	case ruleLogicalInnerJoinAssociativity:
		left, middle := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return left.JoinType == InnerJoinType && middle.JoinType == InnerJoinType
	case ruleLogicalGetToTableFreeScan:
		return op.Op.(LogicalGet).Table == nil
	case ruleLogicalGetToSeqScan:
		return op.Op.(LogicalGet).Table != nil
	case ruleLogicalGetToIndexScan:
		return canIndexScan(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet), cat)
	case ruleLogicalJoinToIndexLoop:
		join := op.Op.(LogicalJoin)
		left := op.Inputs[0].Op.(LogicalGet)
		right := op.Inputs[1]
		return canIndexLoop(join, left, right, cat)
	case ruleLogicalDMLToCreateTableAs:
		_, ok := op.Op.(LogicalDML).Op.(CreateTable)
		return ok
	default:
		return true
	}
}

func (r rule) substitute(op OperatorExpr, cat meta.Catalog) (OperatorExpr, bool) {
	switch r {
	case rulePullFilterThroughJoin:
		return pullFilterThroughJoin(op.Op.(LogicalJoin), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0], op.Inputs[1])
	case rulePullFilterThroughProject:
		return pullFilterThroughProject(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePullFilterThroughAggregate:
		return pullFilterThroughAggregate(op.Op.(LogicalAggregate), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePushExplicitFilterThroughJoin:
		return pushExplicitFilterThroughJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalJoin), op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1]), true
	case rulePushImplicitFilterThroughJoin:
		return pushImplicitFilterThroughJoin(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1])
	case rulePushFilterThroughProject:
		return pushFilterThroughProject(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Inputs[0])
	case ruleCombineConsecutiveFilters:
		return combineConsecutiveFilters(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0]), true
	case ruleCombineConsecutiveProjects:
		return combineConsecutiveProjects(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Inputs[0])
	case ruleRemoveSingleJoin:
		return removeSingleJoin(op.Inputs[0].Op.(LogicalProject), op.Inputs[1]), true
	case rulePushImplicitFilterThroughNestedLoop:
		return pushImplicitFilterThroughNestedLoop(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1])
	case ruleMarkJoinToSemiJoin:
		return markJoinToSemiJoin(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalInnerJoinCommutivity:
		return logicalInnerJoinCommutivity(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalInnerJoinAssociativity:
		left, middle, right := op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1], op.Inputs[1]
		leftChildJoin, parentJoin := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return logicalInnerJoinAssociativity(left, leftChildJoin, middle, parentJoin, right), true
	case ruleLogicalGetToTableFreeScan:
		return OperatorExpr{TableFreeScan{}, op.Inputs, nil}, true
	case ruleLogicalGetToSeqScan:
		return OperatorExpr{SeqScan{op.Op.(LogicalGet)}, op.Inputs, nil}, true
	case ruleLogicalGetToIndexScan:
		return indexScan(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet), cat), true
	case ruleLogicalFilterToFilter:
		return OperatorExpr{Filter{op.Op.(LogicalFilter)}, op.Inputs, nil}, true
	case ruleLogicalProjectToProject:
		return OperatorExpr{Project{op.Op.(LogicalProject)}, op.Inputs, nil}, true
	case ruleLogicalJoinToNestedLoop:
		join := op.Op.(LogicalJoin)
		return OperatorExpr{NestedLoop{join}, op.Inputs, nil}, true
	case ruleLogicalJoinToIndexLoop:
		join := op.Op.(LogicalJoin)
		left := op.Inputs[0].Op.(LogicalGet)
		right := op.Inputs[1]
		return indexLoop(join, left, right, cat), true
	case ruleLogicalJoinToHashJoin:
		return logicalJoinToHashJoin(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1])
	case ruleLogicalAggregateToAggregateType:
		return OperatorExpr{Aggregate{op.Op.(LogicalAggregate)}, op.Inputs, nil}, true
	case ruleLogicalLimitToLimitType:
		return OperatorExpr{Limit{op.Op.(LogicalLimit)}, op.Inputs, nil}, true
	case ruleLogicalSortToSortType:
		return OperatorExpr{Sort{op.Op.(LogicalSort)}, op.Inputs, nil}, true
	case ruleLogicalSetOperationToSetOperation:
		return OperatorExpr{SetOperation{op.Op.(LogicalSetOperation)}, op.Inputs, nil}, true
	case ruleLogicalWithToCreateTempTable:
		return OperatorExpr{CreateTempTable{}, op.Inputs, nil}, true
	case ruleLogicalGetWithToGetTempTable:
		return OperatorExpr{GetTempTable{op.Op.(LogicalGetWith)}, op.Inputs, nil}, true
	case ruleLogicalInsertToInsert:
		return OperatorExpr{Insert{op.Op.(LogicalInsert)}, op.Inputs, nil}, true
	case ruleLogicalValuesToValues:
		return OperatorExpr{Values{op.Op.(LogicalValues)}, op.Inputs, nil}, true
	case ruleLogicalUpdateToUpdate:
		return OperatorExpr{Update{op.Op.(LogicalUpdate)}, op.Inputs, nil}, true
	case ruleLogicalDeleteToDelete:
		return OperatorExpr{Delete{op.Op.(LogicalDelete)}, op.Inputs, nil}, true
	case ruleLogicalDMLToExecuteDML:
		return OperatorExpr{ExecuteDML{op.Op.(LogicalDML).Op}, nil, nil}, true
	case ruleLogicalDMLToCreateTableAs:
		return OperatorExpr{CreateTableAs{op.Op.(LogicalDML).Op.(CreateTable)}, op.Inputs, nil}, true
	default:
		panic(r)
	}
}

func canIndexScan(filter LogicalFilter, get LogicalGet, cat meta.Catalog) bool {
	return chooseIndexScan(filter, get, cat) != nil
}
func indexScan(filter LogicalFilter, get LogicalGet, cat meta.Catalog) OperatorExpr {
	index := chooseIndexScan(filter, get, cat)
	equals, remaining := extractPrefixFilter(filter.Predicates, index)
	scan := makeExpr(IndexScan{get.Table, index, equals})
	if len(remaining) > 0 {
		scan = makeExpr(Filter{LogicalFilter{remaining}}, scan)
	}
	return scan
}
func chooseIndexScan(filter LogicalFilter, get LogicalGet, cat meta.Catalog) []*zetasql.ResolvedColumnProto {
	if index := clusteredIndex(get.Table, cat); isPrefixFilter(filter.Predicates, index) {
		return index
	}
	for _, index := range regularIndex(get.Table, cat) {
		if isPrefixFilter(filter.Predicates, index) {
			return index
		}
	}
	return nil
}
func clusteredIndex(table *zetasql.ResolvedTableScanProto, cat meta.Catalog) []*zetasql.ResolvedColumnProto {
	var key []*zetasql.ResolvedColumnProto
	columns, _, primaryKey, _, clusterBy := cat.Schema(*table.Table.SerializationId)
	for _, i := range meta.KeyColumns(primaryKey, clusterBy) {
		key = append(key, findColumn(table, columns[i]))
	}
	return key
}
func regularIndex(table *zetasql.ResolvedTableScanProto, cat meta.Catalog) [][]*zetasql.ResolvedColumnProto {
	var keys [][]*zetasql.ResolvedColumnProto
	columns, _, _, _, _ := cat.Schema(*table.Table.SerializationId)
	for _, indexColumns := range cat.Indexes(*table.Table.SerializationId) {
		var key []*zetasql.ResolvedColumnProto
		for _, c := range indexColumns {
			key = append(key, findColumn(table, columns[c]))
		}
		keys = append(keys, key)
	}
	return keys
}
func findColumn(table *zetasql.ResolvedTableScanProto, column tuple.Name) *zetasql.ResolvedColumnProto {
	for _, candidate := range table.Parent.ColumnList {
		if column.Name == *candidate.Name {
			return candidate
		}
	}
	panic(column)
}
func isPrefixFilter(predicates []ScalarExpr, key []*zetasql.ResolvedColumnProto) bool {
	for _, k := range key {
		if !containsKeyFilter(predicates, k) {
			return false
		}
	}
	return true
}
func extractPrefixFilter(predicates []ScalarExpr, key []*zetasql.ResolvedColumnProto) (equals []ScalarExpr, remaining []ScalarExpr) {
	equals = make([]ScalarExpr, len(key))
predicateLoop:
	for _, p := range predicates {
		for i, k := range key {
			if equals[i] == nil && isKeyFilter(p, k) {
				equals[i] = keyFilter(p, k)
				continue predicateLoop
			}
		}
		remaining = append(remaining, p)
	}
	return
}
func containsKeyFilter(predicates []ScalarExpr, k *zetasql.ResolvedColumnProto) bool {
	for _, p := range predicates {
		if isKeyFilter(p, k) {
			return true
		}
	}
	return false
}
func isKeyFilter(p ScalarExpr, k *zetasql.ResolvedColumnProto) bool {
	if p, ok := p.(Call); ok && p.Function == FN_EQUAL {
		return p.Args[0].equal(Column{k}) || p.Args[1].equal(Column{k})
	}
	return false
}
func keyFilter(p ScalarExpr, k *zetasql.ResolvedColumnProto) ScalarExpr {
	if p, ok := p.(Call); ok && p.Function == FN_EQUAL {
		if p.Args[0].equal(Column{k}) {
			return p.Args[1]
		}
		if p.Args[1].equal(Column{k}) {
			return p.Args[0]
		}
	}
	panic(p)
}
func canIndexLoop(join LogicalJoin, left LogicalGet, right OperatorExpr, cat meta.Catalog) bool {
	return join.JoinType != OuterJoinType && canIndexScan(LogicalFilter{join.Predicates}, left, cat)
}
func indexLoop(join LogicalJoin, left LogicalGet, right OperatorExpr, cat meta.Catalog) OperatorExpr {
	index := chooseIndexScan(LogicalFilter{join.Predicates}, left, cat)
	equals, remaining := extractPrefixFilter(join.Predicates, index)
	scan := IndexScan{left.Table, index, equals}
	return makeExpr(IndexLoop{scan, join.JoinType, remaining, join.Mark}, right)
}

func pullFilterThroughJoin(join LogicalJoin, filterLeft LogicalFilter, left, right OperatorExpr) (OperatorExpr, bool) {
	corr, uncorr := splitCorrelatedPredicates(filterLeft.Predicates, left)
	// If there are no correlated predicates, pulling the filter upwards is pointless.
	// (pulling filters upwards is generally a bad idea, we only want to do it when we're trying to decorrelate a subquery)
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	predicates := combinePredicates(join.Predicates, corr)
	join = LogicalJoin{join.JoinType, predicates, join.Mark}
	if len(uncorr) > 0 {
		left = makeExpr(LogicalFilter{uncorr}, left)
	}
	return makeExpr(join, left, right), true
}

func pullFilterThroughProject(project LogicalProject, filter LogicalFilter, input OperatorExpr) (OperatorExpr, bool) {
	corr, uncorr := splitCorrelatedPredicates(filter.Predicates, input)
	// If there are no correlated predicates, pulling the filter upwards is pointless.
	// (pulling filters upwards is generally a bad idea, we only want to do it when we're trying to decorrelate a subquery)
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	// If there are uncorrelated predicates, put them back onto the input
	if len(uncorr) > 0 {
		input = makeExpr(LogicalFilter{uncorr}, input)
	}
	// Construct a new outer filter using the correlated predicates
	return makeExpr(LogicalFilter{corr}, makeExpr(project, input)), true
}

func pullFilterThroughAggregate(agg LogicalAggregate, filter LogicalFilter, input OperatorExpr) (OperatorExpr, bool) {
	corr, uncorr := splitCorrelatedPredicates(filter.Predicates, input)
	// If there are no correlated predicates, pulling the filter upwards is pointless.
	// (pulling filters upwards is generally a bad idea, we only want to do it when we're trying to decorrelate a subquery)
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new aggregate operation
	var newAgg LogicalAggregate
	newAgg.GroupBy = make([]*zetasql.ResolvedColumnProto, len(agg.GroupBy))
	copy(newAgg.GroupBy, agg.GroupBy)
	newAgg.Aggregate = agg.Aggregate
	newAgg.AggregateFns = agg.AggregateFns
	newAgg.Distinct = agg.Distinct
	newAgg.IgnoreNulls = agg.IgnoreNulls
	newAgg.As = agg.As
	// Determine the schema of the new aggregate operation from scratch
	newSchema := make(Schema)
	newSchema.AddAll(agg.GroupBy...)
	newSchema.AddAll(agg.As...)
	// We may need to project some additional attributes used by filter
	for _, predicate := range corr {
		for _, c := range predicate.used() {
			if input.props.schema.Contains(c) && !newSchema.Contains(c) {
				newAgg.GroupBy = append(newAgg.GroupBy, c)
				newSchema.Add(c)
			}
		}
	}
	// If there are uncorrelated predicates, put them back onto the input
	if len(uncorr) > 0 {
		input = makeExpr(LogicalFilter{uncorr}, input)
	}
	return makeExpr(LogicalFilter{corr}, makeExpr(newAgg, input)), true
}

func splitCorrelatedPredicates(predicates []ScalarExpr, input OperatorExpr) (corr, uncorr []ScalarExpr) {
	for _, predicate := range predicates {
		if input.props.schema.ContainsAll(predicate.used()) {
			uncorr = append(uncorr, predicate)
		} else {
			corr = append(corr, predicate)
		}
	}
	return
}

func logicalJoinToHashJoin(join LogicalJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var hash HashJoin
	hash.JoinType = join.JoinType
	hash.Mark = join.Mark
	for _, p := range join.Predicates {
		if l, r, ok := isEquiPredicate(p, left.props.schema, right.props.schema); ok {
			hash.EquiLeft = append(hash.EquiLeft, l)
			hash.EquiRight = append(hash.EquiRight, r)
			hash.Predicates = append(hash.Predicates, p)
		} else {
			hash.Predicates = append(hash.Predicates, p)
		}
	}
	return makeExpr(hash, left, right), len(hash.EquiLeft) > 0
}

func isEquiPredicate(p ScalarExpr, leftTable, rightTable Schema) (left, right ScalarExpr, ok bool) {
	call, isCall := p.(Call)
	if !isCall {
		return
	}
	if call.Function != FN_EQUAL {
		return
	}
	leftColumn, rightColumn := call.Args[0].used(), call.Args[1].used()
	if leftColumn.Size() == 0 || rightColumn.Size() == 0 {
		return
	}
	if leftTable.ContainsAll(leftColumn) && rightTable.ContainsAll(rightColumn) {
		return call.Args[0], call.Args[1], true
	}
	if leftTable.ContainsAll(rightColumn) && rightTable.ContainsAll(leftColumn) {
		return call.Args[1], call.Args[0], true
	}
	return
}

func pushExplicitFilterThroughJoin(filter LogicalFilter, join LogicalJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(LogicalJoin{join.JoinType, combinePredicates(filter.Predicates, join.Predicates), join.Mark}, left, right)
}
func combinePredicates(top, bottom []ScalarExpr) []ScalarExpr {
	combined := make([]ScalarExpr, len(top)+len(bottom))
	copy(combined, top)
	copy(combined[len(top):], bottom)
	return combined
}

func pushImplicitFilterThroughJoin(join LogicalJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var newJoin LogicalJoin
	newJoin.JoinType = join.JoinType
	newJoin.Predicates, left, right = pushPredicatesThroughJoin(join.Predicates, left, right)
	newJoin.Mark = join.Mark
	pushedDown := len(newJoin.Predicates) < len(join.Predicates)
	return makeExpr(newJoin, left, right), pushedDown
}
func pushPredicatesThroughJoin(remaining []ScalarExpr, left, right OperatorExpr) ([]ScalarExpr, OperatorExpr, OperatorExpr) {
	remaining, left = usePredicatesInFilter(remaining, left)
	remaining, right = usePredicatesInFilter(remaining, right)
	return remaining, left, right
}
func usePredicatesInFilter(predicates []ScalarExpr, expr OperatorExpr) (remaining []ScalarExpr, filter OperatorExpr) {
	var used []ScalarExpr
	for _, p := range predicates {
		if expr.props.schema.ContainsAll(p.used()) {
			used = append(used, p)
		} else {
			remaining = append(remaining, p)
		}
	}
	if len(used) == 0 {
		return predicates, expr
	}
	return remaining, makeExpr(LogicalFilter{used}, expr)
}
func pushImplicitFilterThroughNestedLoop(join LogicalJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var newJoin LogicalJoin
	newJoin.JoinType = join.JoinType
	newJoin.Predicates, left, right = pushPredicatesThroughNestedLoop(join.Predicates, left, right)
	newJoin.Mark = join.Mark
	pushedDown := len(newJoin.Predicates) < len(join.Predicates)
	return makeExpr(newJoin, left, right), pushedDown
}
func pushPredicatesThroughNestedLoop(remaining []ScalarExpr, left, right OperatorExpr) ([]ScalarExpr, OperatorExpr, OperatorExpr) {
	remaining, left = usePredicatesInNestedLoop(remaining, left, right)
	return remaining, left, right
}
func usePredicatesInNestedLoop(predicates []ScalarExpr, left, right OperatorExpr) (remaining []ScalarExpr, filter OperatorExpr) {
	var used []ScalarExpr
	for _, p := range predicates {
		if left.props.schema.ContainsAny(p.used()) && right.props.schema.ContainsAny(p.used()) {
			used = append(used, p)
		} else {
			remaining = append(remaining, p)
		}
	}
	if len(used) == 0 {
		return predicates, left
	}
	return remaining, makeExpr(LogicalFilter{used}, left)
}

func markJoinToSemiJoin(join LogicalJoin, left, right OperatorExpr) OperatorExpr {
	var project LogicalProject
	project.Compute = []ScalarExpr{Literal{true, tuple.Column{Type: tuple.BOOL}}}
	project.As = []*zetasql.ResolvedColumnProto{join.Mark}
	if isSemiJoin(join) {
		semi := makeExpr(LogicalJoin{SemiJoinType, removeMarkPredicate(join), join.Mark}, left, right)
		return makeExpr(project, semi)
	}
	if isAntiJoin(join) {
		semi := makeExpr(LogicalJoin{AntiJoinType, removeNotMarkPredicate(join), join.Mark}, left, right)
		return makeExpr(project, semi)
	}
	panic("should have failed condition")
}
func isSemiJoin(join LogicalJoin) bool {
	return containsPredicate(join.Predicates, Column{join.Mark})
}
func removeMarkPredicate(join LogicalJoin) []ScalarExpr {
	return removePredicate(join.Predicates, Column{join.Mark})
}
func isAntiJoin(join LogicalJoin) bool {
	return containsPredicate(join.Predicates, Call{Function: FN_NOT, Args: []ScalarExpr{Column{join.Mark}}})
}
func removeNotMarkPredicate(join LogicalJoin) []ScalarExpr {
	return removePredicate(join.Predicates, Call{Function: FN_NOT, Args: []ScalarExpr{Column{join.Mark}}})
}
func containsPredicate(predicates []ScalarExpr, test ScalarExpr) bool {
	for _, p := range predicates {
		if p.equal(test) {
			return true
		}
	}
	return false
}
func removePredicate(predicates []ScalarExpr, test ScalarExpr) []ScalarExpr {
	var keep []ScalarExpr
	for _, p := range predicates {
		if !p.equal(test) {
			keep = append(keep, p)
		}
	}
	return keep
}

func removeSingleJoin(left LogicalProject, right OperatorExpr) OperatorExpr {
	// Convert (SingleJoin (Project x (Get)) _)
	//      to (Project x ... _)
	return makeExpr(LogicalProject{left.Compute, left.As}, right)
}

func pushFilterThroughProject(filter LogicalFilter, project LogicalProject, input OperatorExpr) (OperatorExpr, bool) {
	// Identify "stuck predicates" that depend on expressions in the projection.
	// In principle, we could copy these expressions into the filter,
	// but then we'd have to verify they are deterministic, have no effects, and account for their cost.
	free, stuck := splitFreePredicates(filter.Predicates, project.As)
	if len(free) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new filter operation
	result := makeExpr(project, makeExpr(LogicalFilter{free}, input))
	// If there are stuck predicates, put them back on top
	if len(stuck) > 0 {
		result = makeExpr(LogicalFilter{stuck}, result)
	}
	return result, true
}

func splitFreePredicates(filter []ScalarExpr, project []*zetasql.ResolvedColumnProto) (free, stuck []ScalarExpr) {
	added := make(Schema)
	added.AddAll(project...)
	for _, p := range filter {
		if p.used().ContainsAny(added) {
			stuck = append(stuck, p)
		} else {
			free = append(free, p)
		}
	}
	return
}

func combineConsecutiveFilters(top, bottom LogicalFilter, input OperatorExpr) OperatorExpr {
	var both []ScalarExpr
	both = append(both, bottom.Predicates...)
	both = append(both, top.Predicates...)
	return makeExpr(LogicalFilter{both}, input)
}

func combineConsecutiveProjects(top, bottom LogicalProject, input OperatorExpr) (OperatorExpr, bool) {
	used := make(Schema)
	for _, e := range top.Compute {
		used.Merge(e.used())
	}
	subst := make(map[int64]ScalarExpr)
	for i := range bottom.Compute {
		if !used.Contains(bottom.As[i]) {
			continue
		}
		if !canInline(bottom.Compute[i]) {
			return OperatorExpr{}, false
		}
		subst[*bottom.As[i].ColumnId] = bottom.Compute[i]
	}
	var project LogicalProject
	for i := range bottom.Compute {
		project.Compute = append(project.Compute, bottom.Compute[i])
		project.As = append(project.As, bottom.As[i])
	}
	for i := range top.Compute {
		project.Compute = append(project.Compute, inline(top.Compute[i], subst))
		project.As = append(project.As, top.As[i])
	}
	return makeExpr(project, input), true
}
func canInline(e ScalarExpr) bool {
	if e == nil {
		return true
	}
	switch e := e.(type) {
	case Literal, Column:
		return true
	case Cast:
		return canInline(e.Value)
	default:
		return false
	}
}
func inline(e ScalarExpr, subst map[int64]ScalarExpr) ScalarExpr {
	if e == nil {
		return nil
	}
	switch e := e.(type) {
	case Literal:
		return e
	case Column:
		if e, ok := subst[*e.Column.ColumnId]; ok {
			return e
		}
		return e
	case Call:
		args := make([]ScalarExpr, len(e.Args))
		for i, a := range e.Args {
			args[i] = inline(a, subst)
		}
		return Call{e.Function, args, e.Types, e.Returns}
	case Cast:
		return Cast{inline(e.Value, subst), e.From, e.To}
	default:
		panic(e)
	}
}

func logicalInnerJoinCommutivity(join LogicalJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(join, right, left)
}

// Rearrange left-deep join into right-deep join.
//
//             +---+ parent +---+
//             |                |
//             +                +
//      +--+leftJoin+---+     right
//      |               |
//      +               +
//   leftLeft      leftMiddle
func logicalInnerJoinAssociativity(leftLeft OperatorExpr, leftJoin LogicalJoin, leftMiddle OperatorExpr, parent LogicalJoin, right OperatorExpr) OperatorExpr {
	// Redistribute predicates
	var parentJoinPredicates, rightJoinPredicates []ScalarExpr
	rightSchema := leftMiddle.props.schema.Union(right.props.schema)
	for _, p := range leftJoin.Predicates {
		if rightSchema.ContainsAll(p.used()) {
			rightJoinPredicates = append(rightJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	for _, p := range parent.Predicates {
		if rightSchema.ContainsAll(p.used()) {
			rightJoinPredicates = append(rightJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	// Create new joins
	newRight := makeExpr(LogicalJoin{InnerJoinType, rightJoinPredicates, nil}, leftMiddle, right)
	newParent := makeExpr(LogicalJoin{InnerJoinType, parentJoinPredicates, nil}, leftLeft, newRight)
	return newParent
}

func (r rule) String() string {
	switch r {
	case rulePullFilterThroughJoin:
		return "PullFilterThroughJoin"
	case rulePullFilterThroughProject:
		return "PullFilterThroughProject"
	case rulePullFilterThroughAggregate:
		return "PullFilterThroughAggregate"
	case rulePushExplicitFilterThroughJoin:
		return "PushExplicitFilterThroughJoin"
	case rulePushImplicitFilterThroughJoin:
		return "PushImplicitFilterThroughJoin"
	case rulePushFilterThroughProject:
		return "PushFilterThroughProject"
	case ruleCombineConsecutiveFilters:
		return "CombineConsecutiveFilters"
	case ruleCombineConsecutiveProjects:
		return "CombineConsecutiveProjects"
	case ruleRemoveSingleJoin:
		return "RemoveSingleJoin"
	case rulePushImplicitFilterThroughNestedLoop:
		return "PushImplicitFilterThroughNestedLoop"
	case ruleMarkJoinToSemiJoin:
		return "MarkJoinToSemiJoin"
	case ruleLogicalInnerJoinCommutivity:
		return "LogicalInnerJoinCommutivity"
	case ruleLogicalInnerJoinAssociativity:
		return "LogicalInnerJoinAssociativity"
	case ruleLogicalGetToTableFreeScan:
		return "LogicalGetToTableFreeScan"
	case ruleLogicalGetToSeqScan:
		return "LogicalGetToSeqScan"
	case ruleLogicalGetToIndexScan:
		return "LogicalGetToIndexScan"
	case ruleLogicalFilterToFilter:
		return "LogicalFilterToFilter"
	case ruleLogicalProjectToProject:
		return "LogicalProjectToProject"
	case ruleLogicalJoinToNestedLoop:
		return "LogicalJoinToNestedLoop"
	case ruleLogicalJoinToIndexLoop:
		return "LogicalJoinToIndexLoop"
	case ruleLogicalJoinToHashJoin:
		return "LogicalJoinToHashJoin"
	case ruleLogicalAggregateToAggregateType:
		return "LogicalAggregateToAggregate"
	case ruleLogicalLimitToLimitType:
		return "LogicalLimitToLimit"
	case ruleLogicalSortToSortType:
		return "LogicalSortToSort"
	case ruleLogicalSetOperationToSetOperation:
		return "LogicalSetOperationToSetOperation"
	case ruleLogicalWithToCreateTempTable:
		return "LogicalWithToCreateTempTable"
	case ruleLogicalGetWithToGetTempTable:
		return "LogicalGetWithToGetTempTable"
	case ruleLogicalInsertToInsert:
		return "LogicalInsertToInsert"
	case ruleLogicalValuesToValues:
		return "LogicalValuesToValues"
	case ruleLogicalUpdateToUpdate:
		return "LogicalUpdateToUpdate"
	case ruleLogicalDeleteToDelete:
		return "LogicalDeleteToDelete"
	case ruleLogicalDMLToExecuteDML:
		return "LogicalDMLToExecuteDML"
	case ruleLogicalDMLToCreateTableAs:
		return "LogicalDMLToCreateTableAs"
	default:
		panic(int(r))
	}
}
