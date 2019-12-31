package opt

type ruleMask uint32
type rule uint32

const (
	// Rewrite rules
	rulePushExplicitFilterThroughJoin rule = 1 << iota
	rulePushImplicitFilterThroughJoin
	ruleEmbedFilterIntoGet
	rulePullFilterThroughMarkJoin
	ruleMarkJoinToSemiJoin
	rulePullFilterThroughSingleJoin
	rulePullFilterThroughProject
	rulePullFilterThroughAggregate
	rulePushFilterThroughProject
	ruleCombineConsecutiveFilters
	ruleCombineConsecutiveProjects
	ruleLogicalInnerJoinCommutivity
	ruleLogicalInnerJoinAssociativity
	// Implementation rules
	ruleLogicalGetToTableFreeScan
	ruleLogicalGetToSeqScan
	ruleLogicalFilterToFilter
	ruleLogicalProjectToProject
	ruleLogicalJoinToNestedLoop
	ruleLogicalJoinToHashJoin
	ruleLogicalSingleJoinToRecursive
	ruleLogicalSingleJoinToSingleJoin
	ruleLogicalMarkJoinToRecursive
	ruleLogicalMarkJoinToMarkJoin
	ruleLogicalAggregateToAggregateType
	ruleLogicalLimitToLimitType
	ruleLogicalSortToSortType
	ruleLogicalSetOperationToSetOperation
)

var allRulesList = []rule{
	rulePushExplicitFilterThroughJoin,
	rulePushImplicitFilterThroughJoin,
	ruleEmbedFilterIntoGet,
	rulePullFilterThroughMarkJoin,
	ruleMarkJoinToSemiJoin,
	rulePullFilterThroughSingleJoin,
	rulePullFilterThroughProject,
	rulePullFilterThroughAggregate,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
	ruleLogicalInnerJoinCommutivity,
	ruleLogicalInnerJoinAssociativity,
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalSingleJoinToSingleJoin,
	ruleLogicalSingleJoinToRecursive,
	ruleLogicalMarkJoinToRecursive,
	ruleLogicalMarkJoinToMarkJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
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
	ruleEmbedFilterIntoGet,
	rulePullFilterThroughMarkJoin,
	ruleMarkJoinToSemiJoin,
	rulePullFilterThroughSingleJoin,
	rulePullFilterThroughProject,
	rulePullFilterThroughAggregate,
	rulePushFilterThroughProject,
	ruleCombineConsecutiveFilters,
	ruleCombineConsecutiveProjects,
	ruleLogicalInnerJoinCommutivity,
	ruleLogicalInnerJoinAssociativity,
)

var implementationRules = makeRuleMask(
	ruleLogicalGetToTableFreeScan,
	ruleLogicalGetToSeqScan,
	ruleLogicalFilterToFilter,
	ruleLogicalProjectToProject,
	ruleLogicalJoinToNestedLoop,
	ruleLogicalJoinToHashJoin,
	ruleLogicalSingleJoinToSingleJoin,
	ruleLogicalSingleJoinToRecursive,
	ruleLogicalMarkJoinToRecursive,
	ruleLogicalMarkJoinToMarkJoin,
	ruleLogicalAggregateToAggregateType,
	ruleLogicalLimitToLimitType,
	ruleLogicalSortToSortType,
	ruleLogicalSetOperationToSetOperation,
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
	case ruleEmbedFilterIntoGet:
		return makePattern(LogicalFilterType, makePattern(LogicalGetType))
	case rulePullFilterThroughMarkJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LogicalFilterType, makePattern(LeafType)), makePattern(LeafType))
	case ruleMarkJoinToSemiJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType)))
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
	case ruleLogicalSingleJoinToRecursive:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalMarkJoinToRecursive:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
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
	case ruleMarkJoinToSemiJoin:
		filter := op.Op.(LogicalFilter)
		join := op.Inputs[0].Op.(LogicalMarkJoin)
		if join.Parameters.Size() > 0 {
			return false
		}
		return isMark(filter, join) || isNotMark(filter, join)
	case ruleLogicalGetToTableFreeScan:
		return op.Op.(LogicalGet).Table == nil
	case ruleLogicalGetToSeqScan:
		return op.Op.(LogicalGet).Table != nil
	case ruleLogicalSingleJoinToRecursive:
		return op.Op.(LogicalSingleJoin).Parameters.Size() > 0
	case ruleLogicalSingleJoinToSingleJoin:
		return op.Op.(LogicalSingleJoin).Parameters.Size() == 0
	case ruleLogicalMarkJoinToRecursive:
		return op.Op.(LogicalMarkJoin).Parameters.Size() > 0
	case ruleLogicalMarkJoinToMarkJoin:
		return op.Op.(LogicalMarkJoin).Parameters.Size() == 0
	case ruleLogicalInnerJoinCommutivity:
		return op.Op.(LogicalJoin).JoinType == InnerJoinType
	case ruleLogicalInnerJoinAssociativity:
		left, middle := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return left.JoinType == InnerJoinType && middle.JoinType == InnerJoinType
	default:
		return true
	}
}
func (r rule) substitute(op OperatorExpr) (OperatorExpr, bool) {
	switch r {
	case rulePushExplicitFilterThroughJoin:
		return pushExplicitFilterThroughJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalJoin), op.Scope, op.Inputs[0].Inputs), true
	case rulePushImplicitFilterThroughJoin:
		return pushImplicitFilterThroughJoin(op.Op.(LogicalJoin), op.Scope, op.Inputs)
	case ruleEmbedFilterIntoGet:
		return embedFilterIntoGet(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet), op.Scope), true
	case rulePullFilterThroughMarkJoin:
		return pullFilterThroughMarkJoin(op.Op.(LogicalMarkJoin), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0], op.Inputs[1]), true
	case ruleMarkJoinToSemiJoin:
		return markJoinToSemiJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalMarkJoin), op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1]), true
	case rulePullFilterThroughSingleJoin:
		return pullFilterThroughSingleJoin(op.Op.(LogicalSingleJoin), op.Scope, op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0], op.Inputs[1]), true
	case rulePullFilterThroughProject:
		return pullFilterThroughProject(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePullFilterThroughAggregate:
		return pullFilterThroughAggregate(op.Op.(LogicalAggregate), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePushFilterThroughProject:
		return pushFilterThroughProject(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Scope, op.Inputs[0].Inputs[0])
	case ruleCombineConsecutiveFilters:
		return combineConsecutiveFilters(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0]), true
	case ruleCombineConsecutiveProjects:
		return combineConsecutiveProjects(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalProject), op.Inputs[0].Inputs[0])
	case ruleLogicalInnerJoinCommutivity:
		return logicalInnerJoinCommutivity(op.Op.(LogicalJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalInnerJoinAssociativity:
		left, middle, right := op.Inputs[0].Inputs[0], op.Inputs[0].Inputs[1], op.Inputs[1]
		leftChildJoin, parentJoin := op.Inputs[0].Op.(LogicalJoin), op.Op.(LogicalJoin)
		return logicalInnerJoinAssociativity(left, leftChildJoin, middle, parentJoin, right), true
	case ruleLogicalGetToTableFreeScan:
		return OperatorExpr{TableFreeScan{}, op.Scope, op.Inputs}, true
	case ruleLogicalGetToSeqScan:
		return OperatorExpr{SeqScan{op.Op.(LogicalGet)}, op.Scope, op.Inputs}, true
	case ruleLogicalFilterToFilter:
		return OperatorExpr{Filter{op.Op.(LogicalFilter)}, op.Scope, op.Inputs}, true
	case ruleLogicalProjectToProject:
		return OperatorExpr{Project{op.Op.(LogicalProject)}, op.Scope, op.Inputs}, true
	case ruleLogicalJoinToNestedLoop:
		join := op.Op.(LogicalJoin)
		return OperatorExpr{NestedLoop{join}, op.Scope, op.Inputs}, true
	case ruleLogicalJoinToHashJoin:
		return logicalJoinToHashJoin(op.Op.(LogicalJoin), op.Scope, op.Inputs[0], op.Inputs[1])
	case ruleLogicalSingleJoinToRecursive:
		return logicalSingleJoinToRecursive(op.Op.(LogicalSingleJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalSingleJoinToSingleJoin:
		return logicalSingleJoinToSingleJoin(op.Op.(LogicalSingleJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalMarkJoinToRecursive:
		return logicalMarkJoinToRecursive(op.Op.(LogicalMarkJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalMarkJoinToMarkJoin:
		return logicalMarkJoinToMarkJoin(op.Op.(LogicalMarkJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalAggregateToAggregateType:
		return OperatorExpr{Aggregate{op.Op.(LogicalAggregate)}, op.Scope, op.Inputs}, true
	case ruleLogicalLimitToLimitType:
		return OperatorExpr{Limit{op.Op.(LogicalLimit)}, op.Scope, op.Inputs}, true
	case ruleLogicalSortToSortType:
		return OperatorExpr{Sort{op.Op.(LogicalSort)}, op.Scope, op.Inputs}, true
	case ruleLogicalSetOperationToSetOperation:
		return OperatorExpr{SetOperation{op.Op.(LogicalSetOperation)}, op.Scope, op.Inputs}, true
	default:
		panic(r)
	}
}

func logicalJoinToHashJoin(join LogicalJoin, scope Scope, left, right OperatorExpr) (OperatorExpr, bool) {
	var equi, other []ScalarExpr
	for _, p := range join.Predicates {
		if isEquiPredicate(p, left.Scope, right.Scope) {
			equi = append(equi, p)
		} else {
			other = append(other, p)
		}
	}
	newJoin := makeExpr(HashJoin{join.JoinType, equi, other}, scope, left, right)
	isHashable := len(equi) > 0
	return newJoin, isHashable
}

func logicalSingleJoinToRecursive(join LogicalSingleJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(RecursiveSingleJoin{join.Parameters}, scope, left, right)
}

func logicalSingleJoinToSingleJoin(join LogicalSingleJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(SingleJoin{join.Predicates}, scope, left, right)
}

func logicalMarkJoinToRecursive(join LogicalMarkJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(RecursiveMarkJoin{join.Parameters, join.Mark}, scope, left, right)
}

func logicalMarkJoinToMarkJoin(join LogicalMarkJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(MarkJoin{join.Mark, join.Predicates}, scope, left, right)
}

func isEquiPredicate(p ScalarExpr, leftTable, rightTable Scope) bool {
	call, isCall := p.(CallFn)
	if !isCall {
		return false
	}
	if call.Fn != "ZetaSQL:$equal" {
		return false
	}
	leftColumn, rightColumn := call.Args[0].scope(), call.Args[1].scope()
	if leftColumn.Size() == 0 || rightColumn.Size() == 0 {
		return false
	}
	return leftTable.ContainsAll(leftColumn) && rightTable.ContainsAll(rightColumn) ||
		leftTable.ContainsAll(rightColumn) && rightTable.ContainsAll(leftColumn)
}

func pushExplicitFilterThroughJoin(filter LogicalFilter, join LogicalJoin, scope Scope, inputs []OperatorExpr) OperatorExpr {
	var predicates []ScalarExpr
	predicates = append(predicates, join.Predicates...)
	predicates = append(predicates, filter.Predicates...)
	return OperatorExpr{LogicalJoin{join.JoinType, predicates}, scope, inputs}
}

func pushImplicitFilterThroughJoin(join LogicalJoin, scope Scope, inputs []OperatorExpr) (OperatorExpr, bool) {
	remaining, left := usePredicatesInFilter(join.Predicates, inputs[0])
	remaining, right := usePredicatesInFilter(remaining, inputs[1])
	newJoin := makeExpr(LogicalJoin{join.JoinType, remaining}, scope, left, right)
	pushedDown := len(remaining) < len(join.Predicates)
	return newJoin, pushedDown
}

func usePredicatesInFilter(predicates []ScalarExpr, expr OperatorExpr) (remaining []ScalarExpr, filter OperatorExpr) {
	var used []ScalarExpr
	for _, p := range predicates {
		if expr.Scope.ContainsAll(p.scope()) {
			used = append(used, p)
		} else {
			remaining = append(remaining, p)
		}
	}
	if len(used) == 0 {
		return predicates, expr
	}
	return remaining, makeExpr(LogicalFilter{used}, expr.Scope, expr)
}

func embedFilterIntoGet(filter LogicalFilter, get LogicalGet, scope Scope) OperatorExpr {
	var predicates []ScalarExpr
	predicates = append(predicates, get.Predicates...)
	predicates = append(predicates, filter.Predicates...)
	return makeExpr(LogicalGet{Table: get.Table, Predicates: predicates}, scope)
}

func pullFilterThroughMarkJoin(join LogicalMarkJoin, filter LogicalFilter, left, right OperatorExpr) OperatorExpr {
	parameters := left.Scope.Intersection(join.Parameters)
	scope := right.Scope.Union(makeScope(join.Mark))
	return makeExpr(LogicalMarkJoin{join.Mark, filter.Predicates, parameters}, scope, left, right)
}

func markJoinToSemiJoin(filter LogicalFilter, join LogicalMarkJoin, left, right OperatorExpr) OperatorExpr {
	if isMark(filter, join) {
		return makeExpr(LogicalJoin{SemiJoinType, join.Predicates}, right.Scope, left, right)
	}
	if isNotMark(filter, join) {
		return makeExpr(LogicalJoin{AntiJoinType, join.Predicates}, right.Scope, left, right)
	}
	panic("should have failed condition")
}
func isMark(filter LogicalFilter, join LogicalMarkJoin) bool {
	if len(filter.Predicates) != 1 {
		return false
	}
	return filter.Predicates[0].equal(Column{join.Mark})
}
func isNotMark(filter LogicalFilter, join LogicalMarkJoin) bool {
	if len(filter.Predicates) != 1 {
		return false
	}
	call, isCall := filter.Predicates[0].(CallFn)
	return isCall && call.Fn == "ZetaSQL:$not" && call.Args[0].equal(Column{join.Mark})
}

func pullFilterThroughSingleJoin(join LogicalSingleJoin, scope Scope, filter LogicalFilter, left, right OperatorExpr) OperatorExpr {
	parameters := left.Scope.Intersection(join.Parameters)
	return makeExpr(LogicalSingleJoin{filter.Predicates, parameters}, scope, left, right)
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
		for _, c := range predicate.scope() {
			if input.Scope.Contains(c) && !newScope.Contains(c) {
				newProject.Exprs = append(newProject.Exprs, Attr{nil, c})
				newScope.Add(c)
			}
		}
	}
	// If there are uncorrelated predicates, put them back onto the input
	if len(uncorr) > 0 {
		input = makeExpr(LogicalFilter{uncorr}, input.Scope, input)
	}
	// Construct a new outer filter using the correlated predicates
	return makeExpr(LogicalFilter{corr}, newScope, makeExpr(newProject, newScope, input)), true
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
	newAgg.GroupBy = make([]Attr, len(agg.GroupBy))
	newAgg.Aggregate = make([]Attr, len(agg.Aggregate))
	copy(newAgg.GroupBy, agg.GroupBy)
	copy(newAgg.Aggregate, agg.Aggregate)
	// Determine the scope of the new aggregate operation from scratch
	var newScope = make(Scope)
	for _, c := range agg.GroupBy {
		newScope.Add(c.Column)
	}
	for _, c := range agg.Aggregate {
		newScope.Add(c.Column)
	}
	// We may need to project some additional attributes used by filter
	// TODO need to verify that predicates are simple enough that this won't mess up group-by
	for _, predicate := range corr {
		for _, c := range predicate.scope() {
			if input.Scope.Contains(c) && !newScope.Contains(c) {
				newAgg.GroupBy = append(newAgg.GroupBy, Attr{nil, c})
				newScope.Add(c)
			}
		}
	}
	// If there are uncorrelated predicates, put them back onto the input
	if len(uncorr) > 0 {
		input = makeExpr(LogicalFilter{uncorr}, input.Scope, input)
	}
	return makeExpr(LogicalFilter{corr}, newScope, makeExpr(newAgg, newScope, input)), true
}

func splitCorrelatedPredicates(predicates []ScalarExpr, input OperatorExpr) (corr, uncorr []ScalarExpr) {
	for _, predicate := range predicates {
		if input.Scope.ContainsAll(predicate.scope()) {
			uncorr = append(uncorr, predicate)
		} else {
			corr = append(corr, predicate)
		}
	}
	return
}

func pushFilterThroughProject(filter LogicalFilter, project LogicalProject, projectScope Scope, input OperatorExpr) (OperatorExpr, bool) {
	// Identify "stuck predicates" that depend on expressions in the projection.
	// In principle, we could copy these expressions into the filter,
	// but then we'd have to verify they are deterministic, have no effects, and account for their cost.
	added := project.addedColumns()
	free, stuck := splitFreePredicates(filter.Predicates, added)
	if len(free) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new filter operation
	result := makeExpr(project, projectScope, makeExpr(LogicalFilter{free}, input.Scope, input))
	// If there are stuck predicates, put them back on top
	if len(stuck) > 0 {
		result = makeExpr(LogicalFilter{stuck}, projectScope, result)
	}
	return result, true
}

func splitFreePredicates(exprs []ScalarExpr, added Scope) (free, stuck []ScalarExpr) {
	for _, p := range exprs {
		if p.scope().ContainsAny(added) {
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
	return makeExpr(LogicalFilter{both}, input.Scope, input)
}

func combineConsecutiveProjects(top, bottom LogicalProject, input OperatorExpr) (OperatorExpr, bool) {
	added := bottom.addedColumns()
	// If we can't combine the projects, give up.
	if containsStuckAttrs(top.Exprs, added) {
		return OperatorExpr{}, false
	}
	// Merge expressions from the top projection into the bottom projection
	var both []Attr
	both = append(both, bottom.Exprs...)
	for _, attr := range top.Exprs {
		if attr.Expr != nil {
			both = append(both, attr)
		}
	}
	newBottom := LogicalProject{both}
	newBottomScope := newBottom.computeScope([]Scope{input.Scope})
	return makeExpr(newBottom, newBottomScope, input), true
}

func containsStuckAttrs(attrs []Attr, added Scope) bool {
	for _, p := range attrs {
		if p.Expr != nil && p.Expr.scope().ContainsAny(added) {
			return true
		}
	}
	return false
}

func logicalInnerJoinCommutivity(join LogicalJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(join, scope, right, left)
}

func logicalInnerJoinAssociativity(left OperatorExpr, leftChildJoin LogicalJoin, middle OperatorExpr, parentJoin LogicalJoin, right OperatorExpr) OperatorExpr {
	// Redistribute predicates
	var parentJoinPredicates, rightChildJoinPredicates []ScalarExpr
	rightScope := middle.Scope.Union(right.Scope)
	for _, p := range leftChildJoin.Predicates {
		if rightScope.ContainsAll(p.scope()) {
			rightChildJoinPredicates = append(rightChildJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	for _, p := range parentJoin.Predicates {
		if rightScope.ContainsAll(p.scope()) {
			rightChildJoinPredicates = append(rightChildJoinPredicates, p)
		} else {
			parentJoinPredicates = append(parentJoinPredicates, p)
		}
	}
	// Create new joins
	parentScope := left.Scope.Union(rightScope)
	newRight := makeExpr(LogicalJoin{InnerJoinType, rightChildJoinPredicates}, rightScope, middle, right)
	return makeExpr(LogicalJoin{InnerJoinType, parentJoinPredicates}, parentScope, left, newRight)
}

func (r rule) String() string {
	switch r {
	case rulePushExplicitFilterThroughJoin:
		return "PushExplicitFilterThroughJoin"
	case rulePushImplicitFilterThroughJoin:
		return "PushImplicitFilterThroughJoin"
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
	case ruleLogicalSingleJoinToRecursive:
		return "LogicalSingleJoinToRecursive"
	case ruleLogicalSingleJoinToSingleJoin:
		return "LogicalSingleJoinToSingleJoin"
	case ruleLogicalMarkJoinToRecursive:
		return "LogicalMarkJoinToRecursive"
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
	default:
		panic(int(r))
	}
}
