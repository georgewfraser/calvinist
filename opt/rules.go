package opt

import (
	"reflect"

	"github.com/georgewfraser/calvinist/zetasql"
)

type ruleMask uint64
type rule uint64

const (
	// Rewrite rules
	rulePushExplicitFilterThroughJoin rule = 1 << iota
	rulePushImplicitFilterThroughJoin
	rulePushExplicitFilterThroughMarkJoin
	rulePushImplicitFilterThroughMarkJoin
	rulePushExplicitFilterThroughSingleJoin
	rulePushImplicitFilterThroughSingleJoin
	ruleEmbedFilterIntoGet
	rulePullFilterThroughMarkJoin
	ruleMarkJoinToSemiJoin
	ruleRemoveSingleJoin
	rulePullFilterThroughSingleJoin
	rulePullFilterThroughProject
	rulePullFilterThroughAggregate
	rulePushFilterThroughProject
	ruleCombineConsecutiveFilters
	ruleCombineConsecutiveProjects
	ruleLogicalInnerJoinCommutivity
	ruleLogicalInnerJoinAssociativity
	ruleExpandDistinctAgggregate
	// Implementation rules
	ruleLogicalGetToTableFreeScan
	ruleLogicalGetToSeqScan
	ruleLogicalFilterToFilter
	ruleLogicalProjectToProject
	ruleLogicalJoinToNestedLoop
	ruleLogicalJoinToHashJoin
	ruleLogicalSingleJoinToSingleJoin
	ruleLogicalMarkJoinToMarkJoin
	ruleLogicalAggregateToAggregateType
	ruleLogicalLimitToLimitType
	ruleLogicalSortToSortType
	ruleLogicalSetOperationToSetOperation
	ruleLogicalWithToCreateTempTable
	ruleLogicalGetWithToGetTempTable
	ruleLogicalInsertToInsert
	ruleLogicalUpdateToUpdate
	ruleLogicalDeleteToDelete
	ruleLogicalDMLToExecuteDML
	ruleLogicalDMLToCreateTableAs
)

var allRulesList = []rule{
	rulePushExplicitFilterThroughJoin,
	rulePushImplicitFilterThroughJoin,
	rulePushExplicitFilterThroughMarkJoin,
	rulePushImplicitFilterThroughMarkJoin,
	rulePushExplicitFilterThroughSingleJoin,
	rulePushImplicitFilterThroughSingleJoin,
	ruleEmbedFilterIntoGet,
	rulePullFilterThroughMarkJoin,
	ruleMarkJoinToSemiJoin,
	ruleRemoveSingleJoin,
	rulePullFilterThroughSingleJoin,
	rulePullFilterThroughProject,
	rulePullFilterThroughAggregate,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
	ruleLogicalInnerJoinCommutivity,
	ruleLogicalInnerJoinAssociativity,
	ruleExpandDistinctAgggregate,
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalSingleJoinToSingleJoin,
	ruleLogicalMarkJoinToMarkJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
	ruleLogicalWithToCreateTempTable,
	ruleLogicalGetWithToGetTempTable,
	ruleLogicalInsertToInsert,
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

var rewriteRules = makeRuleMask(
	rulePushExplicitFilterThroughJoin,
	rulePushImplicitFilterThroughJoin,
	rulePushExplicitFilterThroughMarkJoin,
	rulePushImplicitFilterThroughMarkJoin,
	rulePushExplicitFilterThroughSingleJoin,
	rulePushImplicitFilterThroughSingleJoin,
	ruleEmbedFilterIntoGet,
	rulePullFilterThroughMarkJoin,
	ruleMarkJoinToSemiJoin,
	ruleRemoveSingleJoin,
	rulePullFilterThroughSingleJoin,
	rulePullFilterThroughProject,
	rulePullFilterThroughAggregate,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
	ruleLogicalInnerJoinCommutivity,
	ruleLogicalInnerJoinAssociativity,
	ruleExpandDistinctAgggregate,
)

var implementationRules = makeRuleMask(
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalSingleJoinToSingleJoin,
	ruleLogicalMarkJoinToMarkJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
	ruleLogicalWithToCreateTempTable,
	ruleLogicalGetWithToGetTempTable,
	ruleLogicalInsertToInsert,
	ruleLogicalUpdateToUpdate,
	ruleLogicalDeleteToDelete,
	ruleLogicalDMLToExecuteDML,
	ruleLogicalDMLToCreateTableAs,
)

var allRules = rewriteRules | implementationRules

func (b *ruleMask) set(flag rule)      { *b = *b | ruleMask(flag) }
func (b *ruleMask) clear(flag rule)    { *b = *b &^ ruleMask(flag) }
func (b *ruleMask) toggle(flag rule)   { *b = *b ^ ruleMask(flag) }
func (b *ruleMask) has(flag rule) bool { return *b&ruleMask(flag) != 0 }

func (r rule) pattern() pattern {
	switch r {
	case rulePushExplicitFilterThroughJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case rulePushExplicitFilterThroughMarkJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughMarkJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
	case rulePushExplicitFilterThroughSingleJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughSingleJoin:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleEmbedFilterIntoGet:
		return makePattern(LogicalFilterType, makePattern(LogicalGetType))
	case rulePullFilterThroughMarkJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LogicalFilterType, makePattern(LeafType)), makePattern(LeafType))
	case ruleMarkJoinToSemiJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleRemoveSingleJoin:
		return makePattern(LogicalSingleJoinType, makePattern(LogicalProjectType, makePattern(LeafType)), makePattern(LeafType))
	case rulePullFilterThroughSingleJoin:
		return makePattern(LogicalSingleJoinType, makePattern(LogicalFilterType, makePattern(LeafType)), makePattern(LeafType))
	case rulePullFilterThroughProject:
		return makePattern(LogicalProjectType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePullFilterThroughAggregate:
		return makePattern(LogicalAggregateType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePushFilterThroughProject:
		return makePattern(LogicalFilterType, makePattern(LogicalProjectType, makePattern(LeafType)))
	case ruleCombineConsecutiveFilters:
		return makePattern(LogicalFilterType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case ruleCombineConsecutiveProjects:
		return makePattern(LogicalProjectType, makePattern(LogicalProjectType, makePattern(LeafType)))
	case ruleLogicalInnerJoinCommutivity:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalInnerJoinAssociativity:
		return makePattern(LogicalJoinType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)), makePattern(LeafType))
	case ruleExpandDistinctAgggregate:
		return makePattern(LogicalAggregateType, makePattern(LeafType))
	case ruleLogicalGetToTableFreeScan, ruleLogicalGetToSeqScan:
		return makePattern(LogicalGetType)
	case ruleLogicalFilterToFilter:
		return makePattern(LogicalFilterType, makePattern(LeafType))
	case ruleLogicalProjectToProject:
		return makePattern(LogicalProjectType, makePattern(LeafType))
	case ruleLogicalJoinToNestedLoop:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalJoinToHashJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalSingleJoinToSingleJoin:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalMarkJoinToMarkJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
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
	return implementationRules.has(r)
}
func (r rule) promise(opt *Optimizer) int {
	if r.outputIsPhysical() {
		return 2
	}
	return 1
}

func (r rule) condition(op OperatorExpr) bool {
	switch r {
	case rulePushImplicitFilterThroughJoin:
		return len(op.Op.(LogicalJoin).Predicates) > 0
	case rulePushImplicitFilterThroughMarkJoin:
		return len(op.Op.(LogicalMarkJoin).Predicates) > 0
	case rulePushImplicitFilterThroughSingleJoin:
		return len(op.Op.(LogicalSingleJoin).Predicates) > 0
	case ruleMarkJoinToSemiJoin:
		join := op.Op.(LogicalMarkJoin)
		return isSemiJoin(join) || isAntiJoin(join)
	case ruleRemoveSingleJoin:
		project := op.Inputs[0].Op.(LogicalProject)
		left := op.Inputs[0].Inputs[0]
		for _, attr := range project.Exprs {
			if attr.Expr == nil && left.props.schema.Contains(attr.Column) || attr.Expr != nil && attr.Expr.used().ContainsAny(left.props.schema) {
				return false
			}
		}
		return true
	case ruleExpandDistinctAgggregate:
		return containsDistinct(op.Op.(LogicalAggregate))
	case ruleLogicalGetToTableFreeScan:
		return op.Op.(LogicalGet).Table == nil
	case ruleLogicalGetToSeqScan:
		return op.Op.(LogicalGet).Table != nil
	case ruleLogicalMarkJoinToMarkJoin:
		join := op.Op.(LogicalMarkJoin)
		return !isSemiJoin(join) && !isAntiJoin(join)
	case ruleLogicalInnerJoinCommutivity:
		return op.Op.(LogicalJoin).JoinType == InnerJoinType
	case ruleLogicalInnerJoinAssociativity:
		left, middle := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return left.JoinType == InnerJoinType && middle.JoinType == InnerJoinType
	case ruleLogicalAggregateToAggregateType:
		return !containsDistinct(op.Op.(LogicalAggregate))
	case ruleLogicalDMLToCreateTableAs:
		_, ok := op.Op.(LogicalDML).Op.(CreateTable)
		return ok
	default:
		return true
	}
}
func containsDistinct(op LogicalAggregate) bool {
	return false // TODO
}

func (r rule) substitute(op OperatorExpr) (OperatorExpr, bool) {
	switch r {
	case rulePushExplicitFilterThroughJoin:
		return pushExplicitFilterThroughJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalJoin), op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1]), true
	case rulePushImplicitFilterThroughJoin:
		return pushImplicitFilterThroughJoin(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1])
	case rulePushExplicitFilterThroughMarkJoin:
		return pushExplicitFilterThroughMarkJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalMarkJoin), op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1]), true
	case rulePushImplicitFilterThroughMarkJoin:
		return pushImplicitFilterThroughMarkJoin(op.Op.(LogicalMarkJoin), op.Inputs[0], op.Inputs[1])
	case rulePushExplicitFilterThroughSingleJoin:
		return pushExplicitFilterThroughSingleJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalSingleJoin), op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1]), true
	case rulePushImplicitFilterThroughSingleJoin:
		return pushImplicitFilterThroughSingleJoin(op.Op.(LogicalSingleJoin), op.Inputs[0], op.Inputs[1])
	case ruleEmbedFilterIntoGet:
		return embedFilterIntoGet(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet)), true
	case rulePullFilterThroughMarkJoin:
		return pullFilterThroughMarkJoin(op.Op.(LogicalMarkJoin), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0], op.Inputs[1]), true
	case ruleMarkJoinToSemiJoin:
		return markJoinToSemiJoin(op.Op.(LogicalMarkJoin), op.Inputs[0], op.Inputs[1]), true
	case ruleRemoveSingleJoin:
		project := op.Inputs[0].Op.(LogicalProject)
		right := op.Inputs[1]
		return makeExpr(project, right), true
	case rulePullFilterThroughSingleJoin:
		return pullFilterThroughSingleJoin(op.Op.(LogicalSingleJoin), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0], op.Inputs[1]), true
	case rulePullFilterThroughProject:
		return pullFilterThroughProject(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePullFilterThroughAggregate:
		return pullFilterThroughAggregate(op.Op.(LogicalAggregate), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePushFilterThroughProject:
		return pushFilterThroughProject(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Inputs[0])
	case ruleCombineConsecutiveFilters:
		return combineConsecutiveFilters(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0]), true
	case ruleCombineConsecutiveProjects:
		return combineConsecutiveProjects(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Inputs[0])
	case ruleLogicalInnerJoinCommutivity:
		return logicalInnerJoinCommutivity(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalInnerJoinAssociativity:
		left, middle, right := op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1], op.Inputs[1]
		leftChildJoin, parentJoin := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return logicalInnerJoinAssociativity(left, leftChildJoin, middle, parentJoin, right), true
	case ruleExpandDistinctAgggregate:
		return expandDistinctAggregate(op.Op.(LogicalAggregate), op.Inputs[0])
	case ruleLogicalGetToTableFreeScan:
		return OperatorExpr{TableFreeScan{}, op.Inputs, nil}, true
	case ruleLogicalGetToSeqScan:
		return OperatorExpr{SeqScan{op.Op.(LogicalGet)}, op.Inputs, nil}, true
	case ruleLogicalFilterToFilter:
		return OperatorExpr{Filter{op.Op.(LogicalFilter)}, op.Inputs, nil}, true
	case ruleLogicalProjectToProject:
		return OperatorExpr{Project{op.Op.(LogicalProject)}, op.Inputs, nil}, true
	case ruleLogicalJoinToNestedLoop:
		join := op.Op.(LogicalJoin)
		return OperatorExpr{NestedLoop{join}, op.Inputs, nil}, true
	case ruleLogicalJoinToHashJoin:
		return logicalJoinToHashJoin(op.Op.(LogicalJoin), op.Inputs[0], op.Inputs[1])
	case ruleLogicalSingleJoinToSingleJoin:
		return logicalSingleJoinToSingleJoin(op.Op.(LogicalSingleJoin), op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalMarkJoinToMarkJoin:
		return logicalMarkJoinToMarkJoin(op.Op.(LogicalMarkJoin), op.Inputs[0], op.Inputs[1]), true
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

func logicalJoinToHashJoin(join LogicalJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var equi, other []ScalarExpr
	for _, p := range join.Predicates {
		if isEquiPredicate(p, left.props.schema, right.props.schema) {
			equi = append(equi, p)
		} else {
			other = append(other, p)
		}
	}
	newJoin := makeExpr(HashJoin{join.JoinType, equi, other}, left, right)
	isHashable := len(equi) > 0
	return newJoin, isHashable
}

func logicalSingleJoinToSingleJoin(join LogicalSingleJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(SingleJoin{join.Predicates}, left, right)
}

func logicalMarkJoinToMarkJoin(join LogicalMarkJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(MarkJoin{join.Mark, join.Predicates}, left, right)
}

func isEquiPredicate(p ScalarExpr, leftTable, rightTable Scope) bool {
	call, isCall := p.(CallFn)
	if !isCall {
		return false
	}
	if call.Fn != FN_EQUAL {
		return false
	}
	leftColumn, rightColumn := call.Args[0].used(), call.Args[1].used()
	if leftColumn.Size() == 0 || rightColumn.Size() == 0 {
		return false
	}
	return leftTable.ContainsAll(leftColumn) && rightTable.ContainsAll(rightColumn) ||
		leftTable.ContainsAll(rightColumn) && rightTable.ContainsAll(leftColumn)
}

func pushExplicitFilterThroughJoin(filter LogicalFilter, join LogicalJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(LogicalJoin{join.JoinType, combinePredicates(filter.Predicates, join.Predicates)}, left, right)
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
	pushedDown := len(newJoin.Predicates) < len(join.Predicates)
	return makeExpr(newJoin, left, right), pushedDown
}
func pushPredicatesThroughJoin(remaining []ScalarExpr, left, right OperatorExpr) ([]ScalarExpr, OperatorExpr, OperatorExpr) {
	remaining, left = usePredicatesInFilter(remaining, left)
	remaining, right = usePredicatesInFilter(remaining, right)
	return remaining, left, right
}

func pushExplicitFilterThroughMarkJoin(filter LogicalFilter, join LogicalMarkJoin, left, right OperatorExpr) OperatorExpr {
	predicates := combinePredicates(filter.Predicates, join.Predicates)
	return makeExpr(LogicalMarkJoin{join.Mark, predicates}, left, right)
}
func pushImplicitFilterThroughMarkJoin(join LogicalMarkJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var newJoin LogicalMarkJoin
	newJoin.Mark = join.Mark
	newJoin.Predicates, left, right = pushPredicatesThroughJoin(join.Predicates, left, right)
	pushedDown := len(newJoin.Predicates) < len(join.Predicates)
	return makeExpr(newJoin, left, right), pushedDown
}
func pushExplicitFilterThroughSingleJoin(filter LogicalFilter, join LogicalSingleJoin, left, right OperatorExpr) OperatorExpr {
	predicates := combinePredicates(filter.Predicates, join.Predicates)
	return makeExpr(LogicalSingleJoin{predicates}, left, right)
}
func pushImplicitFilterThroughSingleJoin(join LogicalSingleJoin, left, right OperatorExpr) (OperatorExpr, bool) {
	var newJoin LogicalSingleJoin
	newJoin.Predicates, left, right = pushPredicatesThroughJoin(join.Predicates, left, right)
	pushedDown := len(newJoin.Predicates) < len(join.Predicates)
	return makeExpr(newJoin, left, right), pushedDown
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

func embedFilterIntoGet(filter LogicalFilter, get LogicalGet) OperatorExpr {
	var predicates []ScalarExpr
	predicates = append(predicates, get.Predicates...)
	predicates = append(predicates, filter.Predicates...)
	return makeExpr(LogicalGet{Table: get.Table, Predicates: predicates})
}

func pullFilterThroughMarkJoin(join LogicalMarkJoin, filter LogicalFilter, left, right OperatorExpr) OperatorExpr {
	predicates := combinePredicates(join.Predicates, filter.Predicates)
	return makeExpr(LogicalMarkJoin{join.Mark, predicates}, left, right)
}

func markJoinToSemiJoin(join LogicalMarkJoin, left, right OperatorExpr) OperatorExpr {
	projectMark := Attr{Literal{true, reflect.TypeOf(true)}, join.Mark}
	if isSemiJoin(join) {
		semi := makeExpr(LogicalJoin{SemiJoinType, removeMarkPredicate(join)}, left, right)
		return makeExpr(LogicalProject{[]Attr{projectMark}}, semi)
	}
	if isAntiJoin(join) {
		semi := makeExpr(LogicalJoin{AntiJoinType, removeNotMarkPredicate(join)}, left, right)
		return makeExpr(LogicalProject{[]Attr{projectMark}}, semi)
	}
	panic("should have failed condition")
}
func isSemiJoin(join LogicalMarkJoin) bool {
	return containsPredicate(join.Predicates, Column{join.Mark})
}
func removeMarkPredicate(join LogicalMarkJoin) []ScalarExpr {
	return removePredicate(join.Predicates, Column{join.Mark})
}
func isAntiJoin(join LogicalMarkJoin) bool {
	return containsPredicate(join.Predicates, CallFn{Fn: FN_NOT, Args: []ScalarExpr{Column{join.Mark}}})
}
func removeNotMarkPredicate(join LogicalMarkJoin) []ScalarExpr {
	return removePredicate(join.Predicates, CallFn{Fn: FN_NOT, Args: []ScalarExpr{Column{join.Mark}}})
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

func pullFilterThroughSingleJoin(join LogicalSingleJoin, filter LogicalFilter, left, right OperatorExpr) OperatorExpr {
	predicates := combinePredicates(join.Predicates, filter.Predicates)
	return makeExpr(LogicalSingleJoin{predicates}, left, right)
}

func pullFilterThroughProject(project LogicalProject, filter LogicalFilter, input OperatorExpr) (OperatorExpr, bool) {
	corr, uncorr := splitCorrelatedPredicates(filter.Predicates, input)
	// If there are no correlated predicates, pulling the filter upwards is pointless.
	// (pulling filters upwards is generally a bad idea, we only want to do it when we're trying to decorrelate a subquery)
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new project operation
	var newProject LogicalProject
	newProject.Exprs = make([]Attr, len(project.Exprs))
	copy(newProject.Exprs, project.Exprs)
	// Determine the scope of the new project operation from scratch
	var newScope = make(Scope)
	for _, c := range project.Exprs {
		newScope.Add(c.Column)
	}
	// We may need to project some additional attributes used by filter
	for _, predicate := range corr {
		for _, c := range predicate.used() {
			if input.props.schema.Contains(c) && !newScope.Contains(c) {
				newProject.Exprs = append(newProject.Exprs, Attr{nil, c})
				newScope.Add(c)
			}
		}
	}
	// If there are uncorrelated predicates, put them back onto the input
	if len(uncorr) > 0 {
		input = makeExpr(LogicalFilter{uncorr}, input)
	}
	// Construct a new outer filter using the correlated predicates
	return makeExpr(LogicalFilter{corr}, makeExpr(newProject, input)), true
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
	newAgg.Aggregate = make([]CallAggregateFn, len(agg.Aggregate))
	copy(newAgg.GroupBy, agg.GroupBy)
	copy(newAgg.Aggregate, agg.Aggregate)
	// Determine the scope of the new aggregate operation from scratch
	var newScope = make(Scope)
	for _, c := range agg.GroupBy {
		newScope.Add(c)
	}
	for _, c := range agg.Aggregate {
		newScope.Add(c.Column)
	}
	// We may need to project some additional attributes used by filter
	for _, predicate := range corr {
		for _, c := range predicate.used() {
			if input.props.schema.Contains(c) && !newScope.Contains(c) {
				newAgg.GroupBy = append(newAgg.GroupBy, c)
				newScope.Add(c)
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

func pushFilterThroughProject(filter LogicalFilter, project LogicalProject, input OperatorExpr) (OperatorExpr, bool) {
	// Identify "stuck predicates" that depend on expressions in the projection.
	// In principle, we could copy these expressions into the filter,
	// but then we'd have to verify they are deterministic, have no effects, and account for their cost.
	free, stuck := splitFreePredicates(filter.Predicates, project.Exprs)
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

func splitFreePredicates(filter []ScalarExpr, project []Attr) (free, stuck []ScalarExpr) {
	added := make(Scope)
	for _, attr := range project {
		if attr.Expr != nil {
			added.Add(attr.Column)
		}
	}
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
	used := removeUnused(top.Exprs, bottom.Exprs)
	if !canInlineAll(used) {
		return OperatorExpr{}, false
	}
	subst := substMap(used)
	combined := make([]Attr, len(top.Exprs))
	for i, attr := range top.Exprs {
		combined[i] = Attr{inline(attr.Expr, subst), attr.Column}
	}
	return makeExpr(LogicalProject{combined}, input), true
}
func removeUnused(top, bottom []Attr) []Attr {
	used := make(Scope)
	for _, attr := range top {
		if attr.Expr != nil {
			used.Merge(attr.Expr.used())
		}
	}
	var keep []Attr
	for _, attr := range bottom {
		if used.Contains(attr.Column) {
			keep = append(keep, attr)
		}
	}
	return keep
}
func substMap(bottom []Attr) map[int64]ScalarExpr {
	subst := make(map[int64]ScalarExpr, len(bottom))
	for _, attr := range bottom {
		if attr.Expr != nil {
			subst[*attr.Column.ColumnId] = attr.Expr
		}
	}
	return subst
}
func canInlineAll(bottom []Attr) bool {
	for _, attr := range bottom {
		if !canInline(attr.Expr) {
			return false
		}
	}
	return true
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
	case Cast:
		return Cast{inline(e.Value, subst), e.Type}
	default:
		panic(e)
	}
}

func logicalInnerJoinCommutivity(join LogicalJoin, left, right OperatorExpr) OperatorExpr {
	return makeExpr(join, right, left)
}

func logicalInnerJoinAssociativity(left OperatorExpr, leftChildJoin LogicalJoin, middle OperatorExpr, parentJoin LogicalJoin, right OperatorExpr) OperatorExpr {
	// Redistribute predicates
	var parentJoinPredicates, rightChildJoinPredicates []ScalarExpr
	rightScope := middle.props.schema.Union(right.props.schema)
	for _, p := range leftChildJoin.Predicates {
		if rightScope.ContainsAll(p.used()) {
			rightChildJoinPredicates = append(rightChildJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	for _, p := range parentJoin.Predicates {
		if rightScope.ContainsAll(p.used()) {
			rightChildJoinPredicates = append(rightChildJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	// Create new joins
	newRight := makeExpr(LogicalJoin{InnerJoinType, rightChildJoinPredicates}, middle, right)
	return makeExpr(LogicalJoin{InnerJoinType, parentJoinPredicates}, left, newRight)
}

func expandDistinctAggregate(top LogicalAggregate, bottom OperatorExpr) (OperatorExpr, bool) {
	return OperatorExpr{}, false // TODO
}

func (r rule) String() string {
	switch r {
	case rulePushExplicitFilterThroughJoin:
		return "PushExplicitFilterThroughJoin"
	case rulePushImplicitFilterThroughJoin:
		return "PushImplicitFilterThroughJoin"
	case rulePushExplicitFilterThroughMarkJoin:
		return "PushExplicitFilterThroughMarkJoin"
	case rulePushImplicitFilterThroughMarkJoin:
		return "PushImplicitFilterThroughMarkJoin"
	case rulePushExplicitFilterThroughSingleJoin:
		return "PushExplicitFilterThroughSingleJoin"
	case rulePushImplicitFilterThroughSingleJoin:
		return "PushImplicitFilterThroughSingleJoin"
	case ruleEmbedFilterIntoGet:
		return "EmbedFilterIntoGet"
	case rulePullFilterThroughMarkJoin:
		return "PullFilterThroughMarkJoin"
	case ruleMarkJoinToSemiJoin:
		return "MarkJoinToSemiJoin"
	case rulePullFilterThroughSingleJoin:
		return "PullFilterThroughSingleJoin"
	case rulePullFilterThroughProject:
		return "PullFilterThroughProject"
	case rulePullFilterThroughAggregate:
		return "PullFilterThroughAggregate"
	case rulePushFilterThroughProject:
		return "PushFilterThroughProject"
	case ruleCombineConsecutiveFilters:
		return "CombineConsecutiveFilters"
	case ruleCombineConsecutiveProjects:
		return "CombineConsecutiveProjects"
	case ruleLogicalInnerJoinCommutivity:
		return "ReorderJoin"
	case ruleLogicalInnerJoinAssociativity:
		return "ReorderJoin"
	case ruleExpandDistinctAgggregate:
		return "ExpandDistinctAgggregate"
	case ruleLogicalGetToTableFreeScan:
		return "LogicalGetToTableFreeScan"
	case ruleLogicalGetToSeqScan:
		return "LogicalGetToSeqScan"
	case ruleLogicalFilterToFilter:
		return "LogicalFilterToFilter"
	case ruleLogicalProjectToProject:
		return "LogicalProjectToProject"
	case ruleLogicalJoinToNestedLoop:
		return "LogicalJoinToNestedLoop"
	case ruleLogicalJoinToHashJoin:
		return "LogicalJoinToHashJoin"
	case ruleLogicalSingleJoinToSingleJoin:
		return "LogicalSingleJoinToSingleJoin"
	case ruleLogicalMarkJoinToMarkJoin:
		return "LogicalMarkJoinToMarkJoin"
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
