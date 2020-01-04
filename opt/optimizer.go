package opt

import (
	"math"
)

var verbose = false
var prune = true

type Optimizer struct {
	ss    sspace
	rules ruleMask
}

// Optimize explores the search space by applying transformation rules,
// until we've comprehensively explored the space or we've reached maxSteps.
func (opt *Optimizer) Optimize(expr OperatorExpr, stats Stats) (OperatorExpr, Cost) {
	if opt.rules == 0 {
		opt.rules = allRules
	}
	opt.ss.stats = stats
	mexpr := opt.ss.newGroup(expr)
	opt.ss.root = mexpr.parent
	opt.optimizeGroup(mexpr.parent)
	plan := opt.ss.winner(opt.ss.root)
	cost := Cost(math.MaxFloat64)
	winner := opt.ss.groups[opt.ss.root].winner
	if winner != nil {
		cost = winner.cost
	}
	return plan, cost
}
