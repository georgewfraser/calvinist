package opt

type ruleMask uint32

const (
	// Rewrite rules
	rulePushExplicitFilterThroughJoin ruleMask = 1 << iota
	rulePushImplicitFilterThroughJoin
	ruleEmbedFilterIntoGet
	rulePullFilterThroughMarkJoin
	rulePullFilterThroughSingleJoin
	rulePullFilterThroughProject
	rulePullFilterThroughAggregate
	ruleReorderJoin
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
)

var allRulesList = []rule{
	rule(rulePushExplicitFilterThroughJoin),
	rule(rulePushImplicitFilterThroughJoin),
	rule(ruleEmbedFilterIntoGet),
	rule(rulePullFilterThroughMarkJoin),
	rule(rulePullFilterThroughSingleJoin),
	rule(rulePullFilterThroughProject),
	rule(rulePullFilterThroughAggregate),
	rule(ruleReorderJoin),

	rule(ruleLogicalGetToTableFreeScan),
	rule(ruleLogicalGetToSeqScan),
	rule(ruleLogicalFilterToFilter),
	rule(ruleLogicalProjectToProject),
	rule(ruleLogicalJoinToNestedLoop),
	rule(ruleLogicalJoinToHashJoin),
	rule(ruleLogicalSingleJoinToSingleJoin),
	rule(ruleLogicalSingleJoinToRecursive),
	rule(ruleLogicalMarkJoinToRecursive),
	rule(ruleLogicalMarkJoinToMarkJoin),
	rule(ruleLogicalAggregateToAggregateType),
	rule(ruleLogicalLimitToLimitType),
	rule(ruleLogicalSortToSortType),
}

var rewriteRules = rulePushExplicitFilterThroughJoin |
	rulePushImplicitFilterThroughJoin |
	ruleEmbedFilterIntoGet |
	rulePullFilterThroughMarkJoin |
	rulePullFilterThroughSingleJoin |
	rulePullFilterThroughProject |
	rulePullFilterThroughAggregate |
	ruleReorderJoin

var implementationRules = ruleLogicalGetToTableFreeScan |
	ruleLogicalGetToSeqScan |
	ruleLogicalFilterToFilter |
	ruleLogicalProjectToProject |
	ruleLogicalJoinToNestedLoop |
	ruleLogicalJoinToHashJoin |
	ruleLogicalSingleJoinToSingleJoin |
	ruleLogicalSingleJoinToRecursive |
	ruleLogicalMarkJoinToRecursive |
	ruleLogicalMarkJoinToMarkJoin |
	ruleLogicalAggregateToAggregateType |
	ruleLogicalLimitToLimitType |
	ruleLogicalSortToSortType

var allRules = rewriteRules | implementationRules

func (b *ruleMask) set(flag ruleMask)      { *b = *b | flag }
func (b *ruleMask) clear(flag ruleMask)    { *b = *b &^ flag }
func (b *ruleMask) toggle(flag ruleMask)   { *b = *b ^ flag }
func (b *ruleMask) has(flag ruleMask) bool { return *b&flag != 0 }

type rule ruleMask

func (r rule) id() ruleMask {
	return ruleMask(r)
}
func (r rule) pattern() pattern {
	switch ruleMask(r) {
	case rulePushExplicitFilterThroughJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleEmbedFilterIntoGet:
		return makePattern(LogicalFilterType, makePattern(LogicalGetType))
	case rulePullFilterThroughMarkJoin:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePullFilterThroughSingleJoin:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePullFilterThroughProject:
		return makePattern(LogicalProjectType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case rulePullFilterThroughAggregate:
		return makePattern(LogicalAggregateType, makePattern(LogicalFilterType, makePattern(LeafType)))
	case ruleReorderJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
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
	default:
		panic(r)
	}
}
func (r rule) outputIsPhysical() bool {
	return implementationRules.has(ruleMask(r))
}
func (r rule) promise(opt *Optimizer) int {
	if r.outputIsPhysical() {
		return 2
	}
	return 1
}
func (r rule) condition(op OperatorExpr) bool {
	switch ruleMask(r) {
	case rulePushImplicitFilterThroughJoin:
		return len(op.Op.(LogicalJoin).Predicates) > 0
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
	case ruleReorderJoin:
		return op.Op.(LogicalJoin).JoinType != SemiJoinType
	default:
		return true
	}
}
func (r rule) substitute(op OperatorExpr) (OperatorExpr, bool) {
	switch ruleMask(r) {
	case rulePushExplicitFilterThroughJoin:
		return pushExplicitFilterThroughJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalJoin), op.Scope, op.Inputs[0].Inputs), true
	case rulePushImplicitFilterThroughJoin:
		return pushImplicitFilterThroughJoin(op.Op.(LogicalJoin), op.Scope, op.Inputs)
	case ruleEmbedFilterIntoGet:
		return embedFilterIntoGet(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet), op.Scope), true
	case rulePullFilterThroughMarkJoin:
		return pullFilterThroughMarkJoin(op.Op.(LogicalMarkJoin), op.Inputs[0], op.Inputs[1].Op.(LogicalFilter), op.Inputs[1].Inputs[0]), true
	case rulePullFilterThroughSingleJoin:
		return pullFilterThroughSingleJoin(op.Op.(LogicalSingleJoin), op.Scope, op.Inputs[0], op.Inputs[1].Op.(LogicalFilter), op.Inputs[1].Inputs[0]), true
	case rulePullFilterThroughProject:
		return pullFilterThroughProject(op.Op.(LogicalProject), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case rulePullFilterThroughAggregate:
		return pullFilterThroughAggregate(op.Op.(LogicalAggregate), op.Inputs[0].Op.(LogicalFilter), op.Inputs[0].Inputs[0])
	case ruleReorderJoin:
		return reorderJoin(op.Op.(LogicalJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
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

func pullFilterThroughMarkJoin(join LogicalMarkJoin, left OperatorExpr, filter LogicalFilter, right OperatorExpr) OperatorExpr {
	parameters := right.Scope.Intersection(join.Parameters)
	scope := left.Scope.Union(makeScope(join.Mark))
	return makeExpr(LogicalMarkJoin{join.Mark, filter.Predicates, parameters}, scope, left, right)
}

func pullFilterThroughSingleJoin(join LogicalSingleJoin, scope Scope, left OperatorExpr, filter LogicalFilter, right OperatorExpr) OperatorExpr {
	parameters := right.Scope.Intersection(join.Parameters)
	return makeExpr(LogicalSingleJoin{filter.Predicates, parameters}, scope, left, right)
}

func pullFilterThroughProject(project LogicalProject, filter LogicalFilter, input OperatorExpr) (OperatorExpr, bool) {
	corr, uncorr := splitCorrelatedPredicates(filter.Predicates, input)
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new project operation
	var newProject LogicalProject
	newProject.Exprs = make([]Select, len(project.Exprs))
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
				newProject.Exprs = append(newProject.Exprs, Select{nil, c})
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
	if len(corr) == 0 {
		return OperatorExpr{}, false
	}
	// Create a new aggregate operation
	var newAgg LogicalAggregate
	newAgg.GroupBy = make([]Select, len(agg.GroupBy))
	newAgg.Aggregate = make([]Select, len(agg.Aggregate))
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
				newAgg.GroupBy = append(newAgg.GroupBy, Select{nil, c})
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

func reorderJoin(join LogicalJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	var newJoin LogicalJoin
	newJoin.Predicates = join.Predicates
	switch join.JoinType {
	case InnerJoinType, OuterJoinType:
		newJoin.JoinType = join.JoinType
	case LeftJoinType:
		newJoin.JoinType = RightJoinType
	case RightJoinType:
		newJoin.JoinType = LeftJoinType
	default:
		panic(join.JoinType)
	}
	return makeExpr(newJoin, scope, right, left)
}

func (r rule) String() string {
	switch ruleMask(r) {
	case rulePushExplicitFilterThroughJoin:
		return "PushExplicitFilterThroughJoin"
	case rulePushImplicitFilterThroughJoin:
		return "PushImplicitFilterThroughJoin"
	case ruleEmbedFilterIntoGet:
		return "EmbedFilterIntoGet"
	case rulePullFilterThroughMarkJoin:
		return "PullFilterThroughMarkJoin"
	case rulePullFilterThroughSingleJoin:
		return "PullFilterThroughSingleJoin"
	case rulePullFilterThroughProject:
		return "PullFilterThroughProject"
	case rulePullFilterThroughAggregate:
		return "PullFilterThroughAggregate"
	case ruleReorderJoin:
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
	default:
		panic(r)
	}
}
