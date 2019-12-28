package opt

type ruleMask uint16

const (
	// Rewrite rules
	rulePushExplicitFilterThroughJoin ruleMask = 1 << iota
	rulePushImplicitFilterThroughJoin
	ruleEmbedFilterIntoGet
	// Implementation rules
	ruleLogicalGetToTableFreeScan
	ruleLogicalGetToSeqScan
	ruleLogicalFilterToFilter
	ruleLogicalProjectToProject
	ruleLogicalJoinToNestedLoop
	ruleLogicalJoinToHashJoin
	ruleSingleJoinToRecursive
	ruleMarkJoinToRecursive
	ruleLogicalAggregateToAggregateType
	ruleLogicalLimitToLimitType
	ruleLogicalSortToSortType
)

var allRulesList = []rule{
	rule(rulePushExplicitFilterThroughJoin),
	rule(rulePushImplicitFilterThroughJoin),
	rule(ruleEmbedFilterIntoGet),

	rule(ruleLogicalGetToTableFreeScan),
	rule(ruleLogicalGetToSeqScan),
	rule(ruleLogicalFilterToFilter),
	rule(ruleLogicalProjectToProject),
	rule(ruleLogicalJoinToNestedLoop),
	rule(ruleLogicalJoinToHashJoin),
	rule(ruleSingleJoinToRecursive),
	rule(ruleMarkJoinToRecursive),
	rule(ruleLogicalAggregateToAggregateType),
	rule(ruleLogicalLimitToLimitType),
	rule(ruleLogicalSortToSortType),
}

var rewriteRules = rulePushExplicitFilterThroughJoin |
	rulePushImplicitFilterThroughJoin |
	ruleEmbedFilterIntoGet

var implementationRules = ruleLogicalGetToTableFreeScan |
	ruleLogicalGetToSeqScan |
	ruleLogicalFilterToFilter |
	ruleLogicalProjectToProject |
	ruleLogicalJoinToNestedLoop |
	ruleLogicalJoinToHashJoin |
	ruleSingleJoinToRecursive |
	ruleMarkJoinToRecursive |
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
	case ruleSingleJoinToRecursive:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleMarkJoinToRecursive:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalAggregateToAggregateType:
		return makePattern(LogicalAggregateType, makePattern(LeafType))
	case ruleLogicalLimitToLimitType:
		return makePattern(LogicalLimitType, makePattern(LeafType))
	case ruleLogicalSortToSortType:
		return makePattern(LogicalSortType, makePattern(LeafType))
	case rulePushExplicitFilterThroughJoin:
		return makePattern(LogicalFilterType, makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType)))
	case rulePushImplicitFilterThroughJoin:
		return makePattern(LogicalJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleEmbedFilterIntoGet:
		return makePattern(LogicalFilterType, makePattern(LogicalGetType))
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
	case ruleLogicalGetToTableFreeScan:
		return op.Op.(LogicalGet).Table == nil
	case ruleLogicalGetToSeqScan:
		return op.Op.(LogicalGet).Table != nil
	default:
		return true
	}
}
func (r rule) substitute(op OperatorExpr) (OperatorExpr, bool) {
	switch ruleMask(r) {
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
	case ruleSingleJoinToRecursive:
		return singleJoinToRecursive(op.Op.(LogicalSingleJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleMarkJoinToRecursive:
		return markJoinToRecursive(op.Op.(LogicalMarkJoin), op.Scope, op.Inputs[0], op.Inputs[1]), true
	case ruleLogicalAggregateToAggregateType:
		return OperatorExpr{Aggregate{op.Op.(LogicalAggregate)}, op.Scope, op.Inputs}, true
	case ruleLogicalLimitToLimitType:
		return OperatorExpr{Limit{op.Op.(LogicalLimit)}, op.Scope, op.Inputs}, true
	case ruleLogicalSortToSortType:
		return OperatorExpr{Sort{op.Op.(LogicalSort)}, op.Scope, op.Inputs}, true
	case rulePushExplicitFilterThroughJoin:
		return pushExplicitFilterThroughJoin(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalJoin), op.Scope, op.Inputs[0].Inputs), true
	case rulePushImplicitFilterThroughJoin:
		return pushImplicitFilterThroughJoin(op.Op.(LogicalJoin), op.Scope, op.Inputs)
	case ruleEmbedFilterIntoGet:
		return embedFilterIntoGet(op.Op.(LogicalFilter), op.Inputs[0].Op.(LogicalGet), op.Scope), true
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

func singleJoinToRecursive(join LogicalSingleJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(RecursiveSingleJoin{}, scope, left, right)
}

func markJoinToRecursive(join LogicalMarkJoin, scope Scope, left, right OperatorExpr) OperatorExpr {
	return makeExpr(RecursiveMarkJoin{join.Mark}, scope, left, right)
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

func (r rule) String() string {
	switch ruleMask(r) {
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
	case ruleSingleJoinToRecursive:
		return "SingleJoinToRecursive"
	case ruleMarkJoinToRecursive:
		return "MarkJoinToRecursive"
	case ruleLogicalAggregateToAggregateType:
		return "LogicalAggregateToAggregateType"
	case ruleLogicalLimitToLimitType:
		return "LogicalLimitToLimitType"
	case ruleLogicalSortToSortType:
		return "LogicalSortToSortType"
	case rulePushExplicitFilterThroughJoin:
		return "PushExplicitFilterThroughJoin"
	case rulePushImplicitFilterThroughJoin:
		return "PushImplicitFilterThroughJoin"
	case ruleEmbedFilterIntoGet:
		return "EmbedFilterIntoGet"
	default:
		panic(r)
	}
}
