package opt

type ruleMask uint16

const (
	ruleLogicalGetToTableFreeScan ruleMask = 1 << iota
	ruleLogicalGetToSeqScan
	ruleLogicalFilterToFilter
	ruleLogicalProjectToProject
	ruleLogicalDependentJoinToNestedLoop
	ruleLogicalMarkJoinToNestedLoop
	ruleLogicalSingleJoinToNestedLoop
	ruleLogicalInnerJoinToNestedLoop
	ruleLogicalLeftJoinToNestedLoop
	ruleLogicalRightJoinToNestedLoop
	ruleLogicalOuterJoinToNestedLoop
	ruleLogicalSemiJoinToNestedLoop
	ruleLogicalAggregateToAggregateType
	ruleLogicalLimitToLimitType
	ruleLogicalSortToSortType
)

var allRulesList = []rule{
	rule(ruleLogicalGetToTableFreeScan),
	rule(ruleLogicalGetToSeqScan),
	rule(ruleLogicalFilterToFilter),
	rule(ruleLogicalProjectToProject),
	rule(ruleLogicalDependentJoinToNestedLoop),
	rule(ruleLogicalMarkJoinToNestedLoop),
	rule(ruleLogicalSingleJoinToNestedLoop),
	rule(ruleLogicalInnerJoinToNestedLoop),
	rule(ruleLogicalLeftJoinToNestedLoop),
	rule(ruleLogicalRightJoinToNestedLoop),
	rule(ruleLogicalOuterJoinToNestedLoop),
	rule(ruleLogicalSemiJoinToNestedLoop),
	rule(ruleLogicalAggregateToAggregateType),
	rule(ruleLogicalLimitToLimitType),
	rule(ruleLogicalSortToSortType),
}

var logicalRules = ruleMask(0)

var physicalRules = ruleLogicalGetToTableFreeScan |
	ruleLogicalGetToSeqScan |
	ruleLogicalFilterToFilter |
	ruleLogicalProjectToProject |
	ruleLogicalDependentJoinToNestedLoop |
	ruleLogicalMarkJoinToNestedLoop |
	ruleLogicalSingleJoinToNestedLoop |
	ruleLogicalInnerJoinToNestedLoop |
	ruleLogicalLeftJoinToNestedLoop |
	ruleLogicalRightJoinToNestedLoop |
	ruleLogicalOuterJoinToNestedLoop |
	ruleLogicalSemiJoinToNestedLoop |
	ruleLogicalAggregateToAggregateType |
	ruleLogicalLimitToLimitType |
	ruleLogicalSortToSortType

var allRules = logicalRules | physicalRules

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
	case ruleLogicalDependentJoinToNestedLoop:
		return makePattern(LogicalDependentJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalMarkJoinToNestedLoop:
		return makePattern(LogicalMarkJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalSingleJoinToNestedLoop:
		return makePattern(LogicalSingleJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalInnerJoinToNestedLoop:
		return makePattern(LogicalInnerJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalLeftJoinToNestedLoop:
		return makePattern(LogicalLeftJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalRightJoinToNestedLoop:
		return makePattern(LogicalRightJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalOuterJoinToNestedLoop:
		return makePattern(LogicalOuterJoinType, makePattern(LeafType), makePattern(LeafType))
	case ruleLogicalSemiJoinToNestedLoop:
		return makePattern(LogicalSemiJoinType, makePattern(LeafType), makePattern(LeafType))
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
	return physicalRules.has(ruleMask(r))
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
func (r rule) substitute(op OperatorExpr) OperatorExpr {
	switch ruleMask(r) {
	case ruleLogicalGetToTableFreeScan:
		return OperatorExpr{TableFreeScan{}, op.Inputs}
	case ruleLogicalGetToSeqScan:
		return OperatorExpr{SeqScan{op.Op.(LogicalGet)}, op.Inputs}
	case ruleLogicalFilterToFilter:
		return OperatorExpr{Filter{op.Op.(LogicalFilter)}, op.Inputs}
	case ruleLogicalProjectToProject:
		return OperatorExpr{Project{op.Op.(LogicalProject)}, op.Inputs}
	case ruleLogicalDependentJoinToNestedLoop:
		panic("TODO")
	case ruleLogicalMarkJoinToNestedLoop:
		panic("TODO")
	case ruleLogicalSingleJoinToNestedLoop:
		panic("TODO")
	case ruleLogicalInnerJoinToNestedLoop:
		join := op.Op.(LogicalInnerJoin)
		return OperatorExpr{NestedLoop{join.abstractJoin, join.Type()}, op.Inputs}
	case ruleLogicalLeftJoinToNestedLoop:
		join := op.Op.(LogicalLeftJoin)
		return OperatorExpr{NestedLoop{join.abstractJoin, join.Type()}, op.Inputs}
	case ruleLogicalRightJoinToNestedLoop:
		join := op.Op.(LogicalRightJoin)
		return OperatorExpr{NestedLoop{join.abstractJoin, join.Type()}, op.Inputs}
	case ruleLogicalOuterJoinToNestedLoop:
		join := op.Op.(LogicalOuterJoin)
		return OperatorExpr{NestedLoop{join.abstractJoin, join.Type()}, op.Inputs}
	case ruleLogicalSemiJoinToNestedLoop:
		panic("TODO")
	case ruleLogicalAggregateToAggregateType:
		return OperatorExpr{Aggregate{op.Op.(LogicalAggregate)}, op.Inputs}
	case ruleLogicalLimitToLimitType:
		return OperatorExpr{Limit{op.Op.(LogicalLimit)}, op.Inputs}
	case ruleLogicalSortToSortType:
		return OperatorExpr{Sort{op.Op.(LogicalSort)}, op.Inputs}
	default:
		panic(r)
	}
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
	case ruleLogicalDependentJoinToNestedLoop:
		return "LogicalDependentJoinToNestedLoop"
	case ruleLogicalMarkJoinToNestedLoop:
		return "LogicalMarkJoinToNestedLoop"
	case ruleLogicalSingleJoinToNestedLoop:
		return "LogicalSingleJoinToNestedLoop"
	case ruleLogicalInnerJoinToNestedLoop:
		return "LogicalInnerJoinToNestedLoop"
	case ruleLogicalLeftJoinToNestedLoop:
		return "LogicalLeftJoinToNestedLoop"
	case ruleLogicalRightJoinToNestedLoop:
		return "LogicalRightJoinToNestedLoop"
	case ruleLogicalOuterJoinToNestedLoop:
		return "LogicalOuterJoinToNestedLoop"
	case ruleLogicalSemiJoinToNestedLoop:
		return "LogicalSemiJoinToNestedLoop"
	case ruleLogicalAggregateToAggregateType:
		return "LogicalAggregateToAggregateType"
	case ruleLogicalLimitToLimitType:
		return "LogicalLimitToLimitType"
	case ruleLogicalSortToSortType:
		return "LogicalSortToSortType"
	default:
		panic(r)
	}
}
