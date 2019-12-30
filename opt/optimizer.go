package opt

import (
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

func (opt *Optimizer) optimize(expr OperatorExpr) (OperatorExpr, Cost) {
	if opt.maxSteps == 0 {
		opt.maxSteps = 10000
	}
	mexpr := opt.ss.newGroup(expr)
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
			return OperatorExpr{Leaf{}, makeScope(), nil}, 0
		}
	}
	winner := opt.ss.groups[mexpr.parent].winner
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
