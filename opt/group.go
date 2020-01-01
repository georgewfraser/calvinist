package opt

import (
	"encoding/binary"
	"hash"
)

// group represents a single logical query, which can be realized by many
// specific logical and physical query plans.
type group struct {
	id groupID
	// logical and physical are the set of all plans that we've discovered
	// that implement the same logical query plan represented by this group.
	logical, physical []*multiExpr
	// props holds the logical characteristics of the output of this part of the query plan.
	// No matter how we implement this group using physical operators,
	// these logical characteristics will not change.
	props logicalProps
	// lowerBound is a crude estimate of the lowest-cost plan we could possibly discover.
	// We calculated it by looking at the logical scope of the current group
	// and considering the minimal cost of joins operator overhead to create it.
	// We use lowerBound to stop early when we know the cost of the current group
	// will exceed the upperBound.
	lowerBound Cost
	// upperBound is calculated by taking a winning plan and propagating a goal downwards.
	// We need to find a plan that is better than upperBound, or it will be ignored
	// because it's worse than a plan we already know about.
	upperBound Cost
	// winner holds the best physical plan discovered so far.
	winner *winner
	// explored is marked true on the first invocation of optimizeGroup,
	// whose job is to make sure optimizeExpr is called on every group at least once.
	explored bool
}

type logicalProps struct {
	cardinality int64
	// schema contains all attributes that are defined within this expression
	// and available in the output of this operator.
	schema Scope
	// free contains attributes that are used within this expression,
	// but defined outside and passed in as part of a correlated subquery.
	// TODO delete this, it's not accurate during transformations
	free Scope
}

type groupID int

type winner struct {
	plan *multiExpr
	cost Cost
}

func (g *group) add(mexpr *multiExpr) {
	if mexpr.op.Type().IsPhysical() {
		g.physical = append(g.physical, mexpr)
	} else {
		g.logical = append(g.logical, mexpr)
	}
}

// multiExpr represents a part of a group.
// Unlike group, which represents *all* equivalent query plans,
// multiExpr specifies operator at the top of a the query.
// The rest of the tree is formed of groups which each represent a class of queries.
type multiExpr struct {
	// The top operation in this query.
	op Operator
	// The inputs to op. These inputs are represented using group,
	// so they represent a class of equivalent plans rather than a single plan.
	inputs []groupID
	// The group that this multiExpr is a member of. The parent group
	// may contain many other plans that are logically equivalent to this multiExpr.
	parent groupID
	// As we try different *logical* transformation rules,
	// we will record the fact that we've already tried this rule on this multi-expression
	// so we can avoid checking it agin. It's safe to mark transformations as complete,
	// because we explore the inputs to each multiExpr before we start
	// applying transformation rules to the parent.
	fired ruleMask
}

func (m *multiExpr) winner(opt *Optimizer) OperatorExpr {
	inputs := make([]OperatorExpr, len(m.inputs))
	for i, gid := range m.inputs {
		inputs[i] = opt.ss.groups[gid].winner.plan.winner(opt)
	}
	return OperatorExpr{m.op, inputs, nil}
}

func (m *multiExpr) hashLogic(h hash.Hash32) {
	m.op.hash(h)
	for _, gid := range m.inputs {
		binary.Write(h, binary.LittleEndian, gid)
	}
}

func (m *multiExpr) equalLogic(n *multiExpr) bool {
	if !m.op.equal(n.op) {
		return false
	}
	if len(m.inputs) != len(n.inputs) {
		return false
	}
	for i := range m.inputs {
		if m.inputs[i] != n.inputs[i] {
			return false
		}
	}
	return true
}
