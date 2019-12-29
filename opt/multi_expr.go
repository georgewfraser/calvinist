package opt

import (
	"encoding/binary"
	"fmt"
	"hash"
	"strings"
)

// M_EXPR is a compact form of EXPR which utilizes sharing.  Inputs are
// GROUPs instead of EXPRs, so the M_EXPR embodies several EXPRs.
// All searching is done with M_EXPRs, so each contains lots of state.
type multiExpr struct {
	op     Operator
	inputs []groupID
	parent groupID
	fired  ruleMask
}

func (m *multiExpr) winner(opt *Optimizer) OperatorExpr {
	inputs := make([]OperatorExpr, len(m.inputs))
	for i, gid := range m.inputs {
		inputs[i] = opt.ss.groups[gid].winner.plan.winner(opt)
	}
	scope := opt.ss.groups[m.parent].scope
	return OperatorExpr{m.op, scope, inputs}
}

func (m *multiExpr) hash(h hash.Hash32) {
	m.op.hash(h)
	for _, gid := range m.inputs {
		binary.Write(h, binary.LittleEndian, gid)
	}
}

func (m *multiExpr) equal(n *multiExpr) bool {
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

// The main problem, and its subproblems, consist of
// a search to find the cheapest MultiExpression in a GROUP,
// satisfying some context.
//
// A GROUP includes a collection of logically equivalent M_EXPR's.
// The GROUP also contains logical properties shared by all M_EXPR's
// in the group.
//
// A GROUP also contains a winner's circle consisting of winners from
// previous searches of the GROUP.  Note that each search may of the
// GROUP may have different contexts and thus different winners.
//
// A GROUP can also be thought of as a temporary collection, or
// subquery, in a computation of the main query.
//
// We assume the following three conditions are equivalent:
// (1) There is a winner (maybe with null *plan) for some property, with done==true
// (2) The group contains all possible logical and physical expressions except for
// 	enforcers
// (3) The bit "optimized" is turned on.
//
// And any of these imply:
// (4) For any property P, the cheapest plan for property P is either in G or
//     is an enforcer for P
//
// The truth of the above assumptions depend on whether we fire all
// applicable rules when the property is ANY.
type group struct {
	id                groupID
	logical, physical []*multiExpr
	logicalCost       logicalCost
	scope             Scope
	winner            *winner
	explored          bool
}

type groupID int

type winner struct {
	plan *multiExpr
	cost Cost
}

func (g *group) add(mexpr *multiExpr) {
	mexpr.parent = g.id
	if mexpr.op.Type().IsPhysical() {
		g.physical = append(g.physical, mexpr)
	} else {
		g.logical = append(g.logical, mexpr)
	}
}

func (mexpr *multiExpr) format(ss *sspace) string {
	var s strings.Builder
	s.WriteRune('(')
	s.WriteString(fmt.Sprintf("%d:", mexpr.parent))
	s.WriteString(mexpr.formatCostSoFar(ss))
	s.WriteRune(':')
	s.WriteString(mexpr.op.String())
	for _, input := range mexpr.inputs {
		s.WriteRune(' ')
		inputGroup := ss.groups[input]
		s.WriteString(fmt.Sprintf("%d:", input))
		if inputGroup.winner != nil {
			s.WriteString(fmt.Sprintf("%e", inputGroup.winner.cost))
		} else {
			s.WriteString("?")
		}
	}
	s.WriteRune(')')
	return s.String()
}

func (mexpr *multiExpr) formatCostSoFar(ss *sspace) string {
	if !mexpr.op.Type().IsPhysical() {
		return "?"
	}
	g := ss.groups[mexpr.parent]
	inputs := make([]logicalCost, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputs[i] = ss.groups[gid].logicalCost
	}
	costSoFar := mexpr.op.physicalCost(g.logicalCost, inputs)
	for _, gid := range mexpr.inputs {
		winner := ss.groups[gid].winner
		if winner == nil {
			return "?"
		}
		costSoFar += winner.cost
	}
	return fmt.Sprintf("%e", costSoFar)
}
