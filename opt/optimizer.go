package opt

type Optimizer struct {
	ss    sspace
	rules ruleMask
	tasks []task
}

const verbose = false

func (opt *Optimizer) optimize(expr OperatorExpr) (OperatorExpr, Cost) {
	mexpr := opt.ss.newGroup(expr)
	opt.pushTask(&optimizeGroup{mexpr.parent})
	for len(opt.tasks) > 0 {
		next := opt.popTask()
		if verbose {
			println(next.String())
		}
		next.perform(opt)
	}
	winner := opt.ss.groups[mexpr.parent].winner
	return winner.plan.winner(opt), winner.cost
}

func (opt *Optimizer) pushTask(t task) {
	opt.tasks = append(opt.tasks, t)
	if verbose {
		println("\tpush ", t.String())
	}
}

func (opt *Optimizer) popTask() task {
	end := len(opt.tasks) - 1
	last := opt.tasks[end]
	opt.tasks[end] = nil
	opt.tasks = opt.tasks[:end]
	return last
}
