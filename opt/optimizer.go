package opt

import (
	"math"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

var verbose = false
var prune = true

type Optimizer struct {
	ss           sspace
	rules        ruleMask
	tasks        []task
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
func (opt *Optimizer) Optimize(expr OperatorExpr) (OperatorExpr, Cost) {
	if opt.maxSteps == 0 {
		opt.maxSteps = 10000
	}
	if opt.rules == 0 {
		opt.rules = allRules
	}
	mexpr := opt.ss.newGroup(expr)
	if verbose {
		var s strings.Builder
		opt.ss.explain(mexpr, 0, &s)
		println(">", s.String())
	}
	opt.ss.root = mexpr.parent
	opt.pushTask(&optimizeGroup{mexpr.parent})
	steps := 0
	for len(opt.tasks) > 0 {
		next := opt.popTask()
		if verbose {
			println("!", next.explain(&opt.ss))
		}
		next.perform(opt)
		steps++
		if steps > opt.maxSteps {
			break
		}
	}
	winner := opt.ss.groups[opt.ss.root].winner
	if winner == nil {
		return OperatorExpr{Leaf{}, nil, nil}, Cost(math.MaxFloat64)
	}
	if verbose {
		var s strings.Builder
		opt.ss.explain(winner.plan, 0, &s)
		println("^", s.String())
	}
	return winner.plan.winner(opt), winner.cost
}

func (opt *Optimizer) pushTask(t task) {
	if verbose {
		println("<", t.format(&opt.ss))
	}
	opt.tasks = append(opt.tasks, t)
}

func (opt *Optimizer) popTask() task {
	end := len(opt.tasks) - 1
	last := opt.tasks[end]
	opt.tasks[end] = nil
	opt.tasks = opt.tasks[:end]
	return last
}

func (opt *Optimizer) createColumn(table, column string) *zetasql.ResolvedColumnProto {
	opt.countColumns--
	id := opt.countColumns
	return &zetasql.ResolvedColumnProto{
		ColumnId:  &id,
		TableName: &table,
		Name:      &column,
	}
}
