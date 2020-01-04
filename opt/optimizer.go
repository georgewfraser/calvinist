package opt

import (
	"math"

	"github.com/georgewfraser/calvinist/zetasql"
)

var verbose = false
var prune = true

type Optimizer struct {
	ss           sspace
	rules        ruleMask
	countColumns int64
	maxSteps     int
}

func (opt *Optimizer) Convert(q *zetasql.AnyResolvedStatementProto) OperatorExpr {
	var conv Converter
	result := conv.convertAnyStmt(q)
	opt.countColumns = conv.countColumns
	return result
}

// Optimize explores the search space by applying transformation rules,
// until we've comprehensively explored the space or we've reached maxSteps.
func (opt *Optimizer) Optimize(expr OperatorExpr, stats Stats) (OperatorExpr, Cost) {
	if opt.maxSteps == 0 {
		opt.maxSteps = 10000
	}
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
