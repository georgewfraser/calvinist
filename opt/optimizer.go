package opt

import (
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/meta"
)

var verbose = false
var verboseTables = false
var prune = true

func Optimize(expr OperatorExpr, cat meta.Catalog) (OperatorExpr, Cost) {
	var opt optimizer
	opt.ss.cat = cat
	return opt.optimize(expr)
}

type optimizer struct {
	ss    sspace
	rules []rule
}

// optimize explores the search space by applying transformation rules,
// until we've comprehensively explored the space or we've reached maxSteps.
func (opt *optimizer) optimize(expr OperatorExpr) (OperatorExpr, Cost) {
	if len(opt.rules) == 0 {
		opt.rules = optimizationRules
	}
	expr = opt.bottomUpRewrite(expr)
	if expr.correlated() {
		return expr, Cost(math.MaxFloat64)
	}
	expr = opt.topDownRewrite(expr)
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

func (opt *optimizer) bottomUpRewrite(expr OperatorExpr) OperatorExpr {
	var rewrite rewrite
	rewrite.ss.cat = opt.ss.cat
	rewrite.rules = bottomUpRules
	mexpr := rewrite.ss.newGroup(expr)
	return rewrite.bottomUpRewrite(mexpr)
}

func (opt *optimizer) topDownRewrite(expr OperatorExpr) OperatorExpr {
	var rewrite rewrite
	rewrite.ss.cat = opt.ss.cat
	rewrite.rules = topDownRules
	mexpr := rewrite.ss.newGroup(expr)
	return rewrite.topDownRewrite(mexpr)
}
