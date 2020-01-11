package opt

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// sspace represents the space of possible plans that we're exploring.
// The main job of sspace is to memoize every logical plan we've considered so far, to avoid redoing work.
// physical plans are not memoized, because they are always generated directly from logical plans.
type sspace struct {
	// logicalExprs stores a set of distinct logical multiExpr.
	// Logically equivalent multiExpr's can appear multiple times in different groups.
	// Every time we generate a new logical multiExpr,
	// we check to see if the same logic is already present in 1 or more groups.
	logicalExprs [sspaceSize]*multiExpr
	// groups holds every group we've created so far, indexed by groupID.
	groups []*group
	// root is the top of the query we're currently optimizing.
	root groupID
	// stats stores what we know about each table.
	stats Stats
	// withs tracks the groupID of every with-subquery.
	withs map[string]groupID
}

const sspaceSize = 1 << 15

// newGroup creates a new group by converting expr to a multiExpr.
// If expr is a logical expression, we first check if we've encountered it before.
// If there is an existing equivalent logical expression, we return it instead of creating a new group.
func (ss *sspace) newGroup(expr OperatorExpr) *multiExpr {
	mexpr := ss.makeMultiExpr(expr)
	dup := ss.internLogicalExpr(mexpr, true)
	if dup != nil {
		return dup
	}
	// If expr is a physical expr, or this is the first time we have encountered expr, create a new group
	var g group
	g.id = groupID(len(ss.groups))
	g.add(mexpr)
	g.props = ss.logicalProps(mexpr)
	g.lowerBound = ss.stats.computeLowerBoundCost(mexpr, g)
	g.upperBound = Cost(math.MaxFloat64)
	ss.groups = append(ss.groups, &g)
	mexpr.parent = g.id
	return mexpr
}

func (ss *sspace) addToGroup(expr OperatorExpr, parent groupID) *multiExpr {
	mexpr := ss.makeMultiExpr(expr)
	mexpr.parent = parent
	dup := ss.internLogicalExpr(mexpr, false)
	if dup != nil {
		return nil
	}
	// If expr is a physical expr, or this is the first time we have encountered expr, add it to existing group
	ss.groups[parent].add(mexpr)
	return mexpr
}

func (ss *sspace) makeMultiExpr(expr OperatorExpr) *multiExpr {
	// If this is a with clause, register left side groupID so we can find it later
	if with, ok := expr.Op.(LogicalWith); ok {
		if ss.withs == nil {
			ss.withs = make(map[string]groupID)
		}
		left := expr.Inputs[0]
		if left.Op.Type() == LeafType {
			ss.withs[with.Name] = left.Op.(Leaf).gid
		} else {
			ss.withs[with.Name] = ss.newGroup(left).parent
		}
	}
	var mexpr multiExpr
	mexpr.op = expr.Op
	mexpr.inputs = make([]groupID, len(expr.Inputs))
	for i, child := range expr.Inputs {
		if child.Op.Type() == LeafType {
			mexpr.inputs[i] = child.Op.(Leaf).gid
			continue
		}
		mexpr.inputs[i] = ss.newGroup(child).parent
	}
	return &mexpr
}

func (ss *sspace) internLogicalExpr(mexpr *multiExpr, newGroup bool) *multiExpr {
	if !mexpr.op.Type().IsLogical() {
		return nil
	}
	h := fnv.New32()
	mexpr.hashLogic(h)
	i := h.Sum32() % sspaceSize
	for ss.logicalExprs[i] != nil {
		if ss.logicalExprs[i].equalLogic(mexpr) {
			// If we have seen this multiExpr before but in a different group,
			// make a new copy of the multiExpr for the present context.
			// I am pretty sure this is not the same as what's in the Columbia implementation,
			// but without this, as soon as the optimizer discovers a multiExpr appears in two different groups,
			// it effectively abandons the multiExpr in one of the groups.
			if newGroup || ss.logicalExprs[i].parent == mexpr.parent {
				return ss.logicalExprs[i]
			}
		}
		i = (i + 1) % sspaceSize
	}
	ss.logicalExprs[i] = mexpr
	return nil
}

func (ss *sspace) canonical(gid groupID) *multiExpr {
	g := ss.groups[gid]
	if g.winner == nil {
		return g.logical[0]
	}
	return g.winner.plan
}

func (ss *sspace) winner(gid groupID) (OperatorExpr, Cost) {
	g := ss.groups[gid]
	if g.winner == nil {
		return ss.runnerUp(gid), Cost(math.MaxFloat64)
	}
	mexpr := g.winner.plan
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i], _ = ss.winner(gid)
	}
	return OperatorExpr{mexpr.op, inputs, nil}, g.winner.cost
}

func (ss *sspace) runnerUp(gid groupID) OperatorExpr {
	g := ss.groups[gid]
	mexpr := g.logical[0]
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.runnerUp(gid)
	}
	return OperatorExpr{mexpr.op, inputs, nil}
}

func (ss *sspace) explain(mexpr *multiExpr, indent int, s *strings.Builder) {
	g := ss.groups[mexpr.parent]
	for i := 0; i < indent; i++ {
		s.WriteRune('\t')
	}
	s.WriteString(fmt.Sprintf("%d:", mexpr.parent))
	s.WriteString(mexpr.op.String())
	s.WriteString(fmt.Sprintf(" <%d> [%s, %s]", g.props.cardinality, g.lowerBound, g.upperBound))
	for _, gid := range mexpr.inputs {
		s.WriteRune('\n')
		ss.explain(ss.canonical(gid), indent+1, s)
	}
}

// logicalProps computes the logical properties of a group, for example the cardinality of output.
// We use the logical multi-expression that initilized the group (the one stored at group.logicalExprs[0])
// to figure calculate the group's logical properties. Later, we will add other logical and physical multi-expressions to the group,
// but we won't recalculate the logical properties, because by the definition of a group they are the same.
func (ss *sspace) logicalProps(mexpr *multiExpr) logicalProps {
	inputs := make([]logicalProps, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].props
	}
	switch op := mexpr.op.(type) {
	case LogicalGet:
		var props logicalProps
		if op.Table == nil {
			props.schema = emptySchema
			props.cardinality = 1
			return props
		}
		props.schema = makeSchema(op.Table.Parent.ColumnList...)
		props.cardinality = ss.stats.cardinality(op.Table.Table)
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range props.schema {
			props.columnUniqueCardinality[*c.ColumnId] = ss.stats.columnUniqueCardinality(c)
		}
		ss.applySelectivity(ss.totalSelectivity(op.Predicates, props), &props)
		return props
	case LogicalFilter:
		var props logicalProps
		props.schema = inputs[0].schema
		props.cardinality = inputs[0].cardinality
		props.columnUniqueCardinality = make(map[int64]int64)
		for i, c := range inputs[0].columnUniqueCardinality {
			props.columnUniqueCardinality[i] = c
		}
		ss.applySelectivity(ss.totalSelectivity(op.Predicates, props), &props)
		return props
	case LogicalProject:
		var props logicalProps
		props.schema = make(Schema)
		props.cardinality = inputs[0].cardinality
		props.schema.AddAll(op.Retain...)
		props.schema.AddAll(op.As...)
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range op.Retain {
			props.columnUniqueCardinality[*c.ColumnId] = inputs[0].columnUniqueCardinality[*c.ColumnId]
		}
		for i, c := range op.As {
			props.columnUniqueCardinality[*c.ColumnId] = ss.uniqueCardinality(op.Compute[i], inputs[0])
		}
		return props
	case LogicalJoin:
		var props logicalProps
		props.schema = inputs[0].schema.Union(inputs[1].schema)
		left, right := inputs[0].cardinality, inputs[1].cardinality
		props.cardinality = left * right
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range props.schema {
			props.columnUniqueCardinality[*c.ColumnId] = max(inputs[0].columnUniqueCardinality[*c.ColumnId], inputs[1].columnUniqueCardinality[*c.ColumnId])
		}
		if op.JoinType == MarkJoinType {
			props.schema.Add(op.Mark)
		}
		ss.applySelectivity(ss.totalSelectivity(op.Predicates, props), &props)
		// We want (SemiJoin _ _) to have the same selectivity as (Filter $mark.$in (MarkJoin _ _))
		if op.JoinType == SemiJoinType || op.JoinType == AntiJoinType {
			ss.applySelectivity(0.5, &props)
		}
		return props
	case LogicalWith:
		var props logicalProps
		props.schema = inputs[1].schema
		props.cardinality = inputs[1].cardinality
		props.columnUniqueCardinality = inputs[1].columnUniqueCardinality
		return props
	case LogicalGetWith:
		gid, ok := ss.withs[*op.With.WithQueryName]
		if !ok {
			panic(*op.With.WithQueryName)
		}
		var props logicalProps
		props.schema = makeSchema(op.With.Parent.ColumnList...)
		props.cardinality = ss.groups[gid].props.cardinality
		props.columnUniqueCardinality = ss.groups[gid].props.columnUniqueCardinality
		return props
	case LogicalAggregate:
		var props logicalProps
		props.schema = make(Schema)
		props.cardinality = 1
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range op.GroupBy {
			props.cardinality *= inputs[0].columnUniqueCardinality[*c.ColumnId]
			props.columnUniqueCardinality[*c.ColumnId] = inputs[0].columnUniqueCardinality[*c.ColumnId]
		}
		for i := range op.As {
			props.columnUniqueCardinality[*op.As[i].ColumnId] = inputs[0].columnUniqueCardinality[*op.Aggregate[i].ColumnId]
		}
		props.schema.AddAll(op.GroupBy...)
		props.schema.AddAll(op.As...)
		return props
	case LogicalLimit:
		var props logicalProps
		props.schema = inputs[0].schema
		props.cardinality = int64(op.Limit)
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range props.schema {
			props.columnUniqueCardinality[*c.ColumnId] = int64(op.Limit)
		}
		return props
	case LogicalSort:
		return inputs[0]
	case LogicalSetOperation:
		var props logicalProps
		props.schema = inputs[0].schema
		props.cardinality = op.cardinality(inputs)
		props.columnUniqueCardinality = inputs[0].columnUniqueCardinality
		return props
	case LogicalValues:
		var props logicalProps
		props.schema = makeSchema(op.Schema...)
		props.cardinality = int64(len(op.Rows))
		props.columnUniqueCardinality = make(map[int64]int64)
		for _, c := range props.schema {
			props.columnUniqueCardinality[*c.ColumnId] = int64(len(op.Rows))
		}
		return props
	case LogicalInsert, LogicalUpdate, LogicalDelete, LogicalDML:
		var props logicalProps
		props.schema = emptySchema
		props.cardinality = 0
		props.columnUniqueCardinality = make(map[int64]int64)
		return props
	default:
		panic(op)
	}
}

func (ss *sspace) applySelectivity(selectivity float64, props *logicalProps) {
	props.cardinality = max(1, ceil(float64(props.cardinality)*selectivity))
	for i, c := range props.columnUniqueCardinality {
		props.columnUniqueCardinality[i] = max(1, ceil(float64(c)*selectivity))
	}
}

func (ss *sspace) totalSelectivity(predicates []ScalarExpr, props logicalProps) float64 {
	selectivity := 1.0
	for _, p := range predicates {
		selectivity *= ss.predicateSelectivity(p, props)
	}
	return selectivity
}

func (ss *sspace) predicateSelectivity(e ScalarExpr, input logicalProps) float64 {
	switch e := e.(type) {
	case Literal:
		switch e.Value.(bool) {
		case true:
			return 1
		case false:
			return 0
		}
	case Column:
		return 0.5
	case Call:
		// TODO more fns
		switch e.Fn {
		case FN_EQUAL:
			left := ss.uniqueCardinality(e.Args[0], input)
			right := ss.uniqueCardinality(e.Args[1], input)
			return 1 / float64(max(1, max(left, right)))
		default:
			return 0.5
		}
	case Cast:
		return 0.5
	}
	panic(e)
}

func (ss *sspace) uniqueCardinality(e ScalarExpr, input logicalProps) int64 {
	switch e := e.(type) {
	case Literal:
		return 1
	case Column:
		return input.columnUniqueCardinality[*e.Column.ColumnId]
	case Call:
		// TODO more fns
		return 1
	case Cast:
		return ss.uniqueCardinality(e.Value, input)
	}
	panic(e)
}

// physicalCost computes the local cost of the physical operator at the head of a multi-expression tree.
// To compute the total physical cost of an expression, you need to choose a single physical expression
// at every node of the tree and add up the local costs.
func (ss *sspace) physicalCost(mexpr *multiExpr) Cost {
	output := ss.groups[mexpr.parent].props
	inputs := make([]logicalProps, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].props
	}
	switch op := mexpr.op.(type) {
	case TableFreeScan:
		return Cost(0)
	case SeqScan:
		width := int64(len(op.Table.Parent.ColumnList))
		length := ss.stats.cardinality(op.Table.Table)
		return Cost(length*width) * (costCPUReadWrite + costIO) // Predicates are free for some reason?
	case IndexScan:
		width := int64(len(op.Table.Parent.ColumnList))
		length := output.cardinality
		return Cost(length*width)*(costCPUReadWrite+costIO) + Cost(length)*costIndexProbe
	case Filter:
		return Cost(inputs[0].cardinality)*costCPUPred + Cost(output.cardinality)*costTouchCopy
	case Project:
		return Cost(output.cardinality) * costTouchCopy
	case NestedLoop:
		left, right := inputs[0].cardinality, inputs[1].cardinality
		total := Cost(left)*costTouchCopy + Cost(output.cardinality)*costTouchCopy
		if len(op.Predicates) > 0 {
			total += Cost(left*right) * costCPUPred
		}
		// We pay the cost of output twice so that (Project true:$mark (SemiJoin _ _)) is the same cost as (MarkJoin _ _)
		// If we ever allow pushing predicates into joins, filters, and table scans, we will want to eliminate this
		if op.JoinType == MarkJoinType {
			total += Cost(output.cardinality) * costTouchCopy
		}
		// This is a total hack, but we want semi and anti joins to be preferred to mark joins
		if op.JoinType == MarkJoinType || op.JoinType == SingleJoinType {
			total *= 1.01
		}
		return total
	case HashJoin:
		left, right := inputs[0].cardinality, inputs[1].cardinality
		total := Cost(left)*costHashBuild + Cost(right)*costHashProbe + Cost(output.cardinality)*costTouchCopy
		if len(op.Predicates) > len(op.EquiLeft) {
			total += Cost(right) * costCPUPred
		}
		// We pay the cost of output twice so that (Project true:$mark (SemiJoin _ _)) is the same cost as (MarkJoin _ _)
		// If we ever allow pushing predicates into joins, filters, and table scans, we will want to eliminate this
		if op.JoinType == MarkJoinType {
			total += Cost(output.cardinality) * costTouchCopy
		}
		// This is a total hack, but we want semi and anti joins to be preferred to mark joins
		if op.JoinType == MarkJoinType || op.JoinType == SingleJoinType {
			total *= 1.01
		}
		return total
	case CreateTempTable:
		width := int64(inputs[0].schema.Size())
		length := inputs[0].cardinality
		return Cost(length*width) * (costCPUReadWrite + costIO)
	case GetTempTable:
		gid := ss.withs[*op.LogicalGetWith.With.WithQueryName]
		length := ss.groups[gid].props.cardinality
		width := int64(len(op.With.Parent.ColumnList))
		return Cost(length*width) * (costCPUReadWrite + costIO)
	case Aggregate:
		costPerRow := costHashBuild + Cost(len(op.Aggregate))*costCPUApply
		return Cost(inputs[0].cardinality)*costPerRow + Cost(output.cardinality)*costTouchCopy
	case Limit:
		return Cost(0)
	case Sort:
		card := float64(output.cardinality)
		if card == 0 {
			card = 1
		}
		log := 2 * card * math.Log2(card)
		return Cost(log) * costCPUCompMove
	case SetOperation:
		return Cost(output.cardinality) * costTouchCopy
	case Values:
		return Cost(output.cardinality) * costTouchCopy
	case Insert, Update, Delete, CreateTableAs:
		return Cost(inputs[0].cardinality) * (costCPUReadWrite + costIO)
	case ExecuteDML:
		return 0
	default:
		panic(op)
	}
}
