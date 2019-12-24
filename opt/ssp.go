package opt

import (
	"hash/fnv"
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
type SSP struct {
	known [knownTableSize]*multiExpr
	count groupID
}

const knownTableSize = 1 << 15

func (s *SSP) copyIn(expr OperatorExpr) *multiExpr {
	var mexpr multiExpr
	mexpr.op = expr.Op
	mexpr.inputs = make([]groupID, len(expr.Inputs))
	for i, child := range expr.Inputs {
		mexpr.inputs[i] = s.copyIn(child).groupID
	}
	return s.putIfAbsent(&mexpr)
}

func (s *SSP) putIfAbsent(mexpr *multiExpr) *multiExpr {
	h := fnv.New32()
	mexpr.hash(h)
	i := h.Sum32() % knownTableSize
	for s.known[i] != nil {
		if s.known[i].equal(mexpr) {
			return s.known[i]
		}
		i = (i + 1) % knownTableSize
	}
	mexpr.groupID = s.count
	s.count++
	s.known[i] = mexpr
	return mexpr
}
