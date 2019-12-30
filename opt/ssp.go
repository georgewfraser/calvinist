package opt

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// We borrow the term Search Space from AI, where it is a tool for solving a
// problem  In query optimization the problem is to find the cheapest plan
// for a given query subject to certain context (class CONT).
//
// A Search Space typically consists of a collection of possible solutions
// to the problem and its subproblems. Dynamic Programming and
// Memoization are two approaches to using a Search Space to solve a problem.
// Both Dynamic Programming and Memoization partition the possible solutions
// by logical equivalence. We will call each partition a GROUP.  Thus a GROUP
// contains a collection of logically equivalent expressions.
//
// In our setting of query optimization, logical equivalence is query equivalence.
// Each GROUP corresponds to a temporary collection, or a subquery, in a
// computation of the main query.  If the main query is A join B join C, then
// there are GROUPs representing A join B, A join C, C, etc.
//
// In our approach to query optimization, each possible solution in the Search
// Space is represented compactly, by what we call a Multi-expression
// (class M_EXPR).  A solution in the search space can also be represented in
// more detail by an expression (class EXPR).
type sspace struct {
	logicalExprs [knownTableSize]*multiExpr
	groups       []*group
	root         groupID
}

const knownTableSize = 1 << 15

func (ss *sspace) newGroup(expr OperatorExpr) *multiExpr {
	mexpr := ss.makeMultiExpr(expr)
	dup := ss.internLogicalExpr(mexpr)
	if dup != nil {
		return dup
	}
	// If expr is a physical expr, or this is the first time we have encountered expr, create a new group
	var g group
	g.id = groupID(len(ss.groups))
	g.add(mexpr)
	g.logicalCost = ss.computeLogicalCost(mexpr)
	g.scope = ss.computeScope(mexpr)
	g.lowerBound = computeLowerBoundCost(mexpr, g)
	g.upperBound = Cost(math.MaxFloat64)
	ss.groups = append(ss.groups, &g)
	return mexpr
}

func computeLowerBoundCost(mexpr *multiExpr, g group) Cost {
	var total Cost
	// GET operator does not have a CopyOut cost
	if mexpr.op.Type() != LogicalGetType {
		total += touchCopyCost(g.logicalCost, g.scope)
	}
	total += fetchingCost(g.logicalCost, g.scope)
	return total
}

func (ss *sspace) computeLogicalCost(mexpr *multiExpr) logicalCost {
	inputs := make([]logicalCost, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].logicalCost
	}
	return mexpr.op.logicalCost(inputs)
}

func (ss *sspace) computeScope(mexpr *multiExpr) Scope {
	inputs := make([]Scope, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].scope
	}
	return mexpr.op.computeScope(inputs)
}

func (ss *sspace) addToGroup(expr OperatorExpr, parent groupID) *multiExpr {
	mexpr := ss.makeMultiExpr(expr)
	dup := ss.internLogicalExpr(mexpr)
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

func (ss *sspace) internLogicalExpr(mexpr *multiExpr) *multiExpr {
	if mexpr.op.Type().IsPhysical() {
		return nil
	}
	h := fnv.New32()
	mexpr.hash(h)
	i := h.Sum32() % knownTableSize
	for ss.logicalExprs[i] != nil {
		if ss.logicalExprs[i].equal(mexpr) {
			return ss.logicalExprs[i]
		}
		i = (i + 1) % knownTableSize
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
