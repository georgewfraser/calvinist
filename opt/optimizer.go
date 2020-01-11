package opt

import (
	"math"
	"strings"
)

var verbose = false
var verboseTables = false
var prune = true

type Optimizer struct {
	ss    sspace
	rules []rule
}

// Optimize explores the search space by applying transformation rules,
// until we've comprehensively explored the space or we've reached maxSteps.
func (opt *Optimizer) Optimize(expr OperatorExpr, stats Stats) (OperatorExpr, Cost) {
	if len(opt.rules) == 0 {
		opt.rules = optimizationRules
	}
	expr, cost := decorrelate(expr)
	if cost == math.MaxFloat64 {
		return expr, Cost(math.MaxFloat64)
	}
	opt.ss.stats = stats
	mexpr := opt.ss.newGroup(expr)
	if verbose {
		var s strings.Builder
		s.WriteString("Start:\n")
		opt.ss.explain(mexpr, 1, &s)
		println(s.String())
	}
	opt.ss.root = mexpr.parent
	opt.optimizeGroup(mexpr.parent)
	return opt.ss.winner(opt.ss.root)
}

func decorrelate(expr OperatorExpr) (OperatorExpr, Cost) {
	var decorrelate bottomUpRewrite
	decorrelate.rules = decorrelateRules
	decorrelate.goal = func(expr OperatorExpr) bool {
		return !expr.correlated()
	}
	decorrelate.ss.root = decorrelate.ss.newGroup(expr).parent
	decorrelate.rewriteGroup(decorrelate.ss.root)
	return decorrelate.ss.winner(decorrelate.ss.root)
}
