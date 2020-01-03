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
	g.lowerBound = computeLowerBoundCost(mexpr, g)
	g.upperBound = Cost(math.MaxFloat64)
	ss.groups = append(ss.groups, &g)
	mexpr.parent = g.id
	return mexpr
}

// computeLowerBoundCost estimates a minimum possible physical cost for mexpr,
// based on a hypothetical idealized query plan that only has to pay
// the cost of joins and copying tuples between operators.
func computeLowerBoundCost(mexpr *multiExpr, g group) Cost {
	var total Cost
	// GET operator does not have a CopyOut cost
	if mexpr.op.Type() != LogicalGetType {
		total += touchCopyCost(g.props)
	}
	total += fetchingCost(g.props)
	return total
}

func (ss *sspace) logicalProps(mexpr *multiExpr) logicalProps {
	inputs := make([]logicalProps, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].props
	}
	switch op := mexpr.op.(type) {
	case LogicalGet:
		var props logicalProps
		if op.Table == nil {
			props.cardinality = 1
			props.schema = emptyScope
			return props
		}
		props.cardinality = cardinality(op.Table.Table)
		if len(op.Predicates) > 0 {
			props.cardinality /= 2
		}
		props.schema = makeScope(op.Table.Parent.ColumnList...)
		return props
	case LogicalFilter:
		var props logicalProps
		props.cardinality = inputs[0].cardinality
		if len(op.Predicates) > 0 {
			props.cardinality /= 2
		}
		props.schema = inputs[0].schema
		return props
	case LogicalProject:
		var props logicalProps
		props.cardinality = inputs[0].cardinality
		props.schema = schemaFromAttrs(op.Exprs)
		return props
	case LogicalJoin:
		var props logicalProps
		props.cardinality = op.cardinality(inputs)
		props.schema = inputs[0].schema.Union(inputs[1].schema)
		return props
	case LogicalSingleJoin:
		var props logicalProps
		props.cardinality = inputs[1].cardinality
		props.schema = inputs[0].schema.Union(inputs[1].schema)
		return props
	case LogicalMarkJoin:
		var props logicalProps
		props.cardinality = inputs[1].cardinality
		props.schema = inputs[1].schema.Union(makeScope(op.Mark))
		return props
	case LogicalWith:
		var props logicalProps
		props.cardinality = inputs[1].cardinality
		props.schema = inputs[1].schema
		return props
	case LogicalGetWith:
		var props logicalProps
		props.cardinality = 1 // TODO
		props.schema = makeScope(op.With.Parent.ColumnList...)
		return props
	case LogicalAggregate:
		var props logicalProps
		props.cardinality = inputs[0].cardinality / 2
		props.schema = make(Scope)
		props.schema.AddAll(op.GroupBy...)
		for _, call := range op.Aggregate {
			props.schema.Add(call.Column)
		}
		return props
	case LogicalLimit:
		var props logicalProps
		props.cardinality = inputs[0].cardinality / 2
		props.schema = inputs[0].schema
		return props
	case LogicalSort:
		var props logicalProps
		props.cardinality = inputs[0].cardinality
		props.schema = inputs[0].schema
		return props
	case LogicalSetOperation:
		var props logicalProps
		props.cardinality = op.cardinality(inputs)
		props.schema = inputs[0].schema
		return props
	default:
		panic(op)
	}
}
func schemaFromAttrs(attrs []Attr) Scope {
	schema := make(Scope)
	for _, a := range attrs {
		schema.Add(a.Column)
	}
	return schema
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
	if mexpr.op.Type().IsPhysical() {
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
	group := ss.groups[gid]
	if group.winner == nil {
		return group.logical[0]
	}
	return group.winner.plan
}

func (ss *sspace) winner(gid groupID) OperatorExpr {
	var mexpr *multiExpr
	group := ss.groups[gid]
	if group.winner != nil {
		mexpr = group.winner.plan
	} else {
		mexpr = group.logical[0]
	}
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.winner(gid)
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
	if g.upperBound == math.MaxFloat64 {
		s.WriteString(fmt.Sprintf(" [%e, Inf]", g.lowerBound))
	} else {
		s.WriteString(fmt.Sprintf(" [%e, %e]", g.lowerBound, g.upperBound))
	}
	for _, gid := range mexpr.inputs {
		s.WriteRune('\n')
		ss.explain(ss.canonical(gid), indent+1, s)
	}
}
