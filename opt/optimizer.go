package opt

import (
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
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
func (opt *Optimizer) Optimize(expr OperatorExpr) (OperatorExpr, Cost) {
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

func (opt *Optimizer) bottomUpRewrite(expr OperatorExpr) OperatorExpr {
	var rewrite rewrite
	rewrite.ss.cat = opt.ss.cat
	rewrite.rules = bottomUpRules
	mexpr := rewrite.ss.newGroup(expr)
	return rewrite.bottomUpRewrite(mexpr)
}

func (opt *Optimizer) topDownRewrite(expr OperatorExpr) OperatorExpr {
	var rewrite rewrite
	rewrite.ss.cat = opt.ss.cat
	rewrite.rules = topDownRules
	mexpr := rewrite.ss.newGroup(expr)
	return rewrite.topDownRewrite(mexpr)
}

func New(store store.Interface) Optimizer {
	var opt Optimizer
	opt.ss.cat = meta.New(store)
	return opt
}
