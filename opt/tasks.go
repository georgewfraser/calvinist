package opt

import (
	"fmt"
	"sort"
)

type task interface {
	perform(*Optimizer)
	String() string
}

type optimizeGroup struct {
	gid groupID
}

func (t *optimizeGroup) perform(opt *Optimizer) {
	g := opt.ss.groups[t.gid]
	if g.winner != nil {
		return
	}
	for _, mexpr := range g.logical {
		opt.pushTask(&optimizeExpr{mexpr, false})
	}
	for _, mexpr := range g.physical {
		opt.pushTask(&optimizeInputs{mexpr: mexpr})
	}
}

func (t *optimizeGroup) String() string {
	return fmt.Sprintf("optimizeGroup group:%d", t.gid)
}

type optimizeExpr struct {
	mexpr   *multiExpr
	explore bool
}

func (t *optimizeExpr) perform(opt *Optimizer) {
	var promising todoList
	for _, rule := range allRulesList {
		// Is this rule active?
		if !opt.rules.has(rule.id()) {
			continue
		}
		// Have we already applied this rule to this multi-expression?
		if t.mexpr.fired.has(rule.id()) {
			continue
		}
		// If we are exploring, rather than optimizing, skip physical expressions:
		if t.explore && rule.outputIsPhysical() {
			continue
		}
		// Does the pattern match the multi-expression?
		if rule.pattern().op != LeafType && rule.pattern().op != t.mexpr.op.Type() {
			continue
		}
		// Does the arity of the pattern match the multi-expression?
		if len(rule.pattern().inputs) != len(t.mexpr.inputs) {
			continue
		}
		// If the rule seems promising, add it to the todo list:
		promise := rule.promise(opt)
		if promise > 0 {
			promising = append(promising, todo{promise, rule})
		}
	}
	// Enqueue apply-rule tasks.
	// Tasks are performed last-in-first-out,
	// so this will result in the highest-promise tasks being performed first.
	sort.Sort(promising)
	for _, todo := range promising {
		opt.pushTask(&applyRule{todo.rule, t.mexpr, t.explore})
		for i, inputPattern := range todo.rule.pattern().inputs {
			if len(inputPattern.inputs) > 0 {
				opt.pushTask(&exploreGroup{t.mexpr.inputs[i]})
			}
		}
	}
}

func (t *optimizeExpr) String() string {
	if t.explore {
		return fmt.Sprintf("optimizeExpr (explore) group:%d", t.mexpr.parent)
	}
	return fmt.Sprintf("optimizeExpr group:%d", t.mexpr.parent)
}

type todo struct {
	promise int
	rule    rule
}
type todoList []todo

func (list todoList) Len() int           { return len(list) }
func (list todoList) Less(i, j int) bool { return list[i].promise < list[j].promise }
func (list todoList) Swap(i, j int)      { list[i], list[j] = list[j], list[i] }

type applyRule struct {
	rule    rule
	mexpr   *multiExpr
	explore bool
}

func (t *applyRule) perform(opt *Optimizer) {
	if t.mexpr.fired.has(t.rule.id()) {
		return
	}
	for _, before := range bind(&opt.ss, t.mexpr, t.rule.pattern()) {
		// Does this rule apply to this expr?
		if !t.rule.condition(before) {
			continue
		}
		// Apply the rule:
		after, ok := t.rule.substitute(before)
		if !ok {
			continue
		}
		newMexpr := opt.ss.addToGroup(after, t.mexpr.parent)
		// Do we already know about this substitution?
		if newMexpr == nil {
			continue
		}
		if newMexpr.op.Type().IsPhysical() {
			// If rule produced a physical implementation, cost the implementation:
			opt.pushTask(&optimizeInputs{mexpr: newMexpr})
		} else {
			// If rule produced a new new logical expression, optimize it:
			opt.pushTask(&optimizeExpr{newMexpr, t.explore})
		}
	}
	t.mexpr.fired.set(t.rule.id())
}

func (t *applyRule) String() string {
	if t.explore {
		return fmt.Sprintf("applyRule (explore) %s group:%d", t.rule.String(), t.mexpr.parent)
	}
	return fmt.Sprintf("applyRule %s group:%d", t.rule.String(), t.mexpr.parent)
}

type exploreGroup struct {
	gid groupID
}

func (t *exploreGroup) perform(opt *Optimizer) {
	group := opt.ss.groups[t.gid]
	if group.explored {
		return
	}
	for _, mexpr := range group.logical {
		opt.pushTask(&optimizeExpr{mexpr, true})
	}
	group.explored = true
}

func (t *exploreGroup) String() string {
	return fmt.Sprintf("exploreGroup group:%d", t.gid)
}

type optimizeInputs struct {
	mexpr        *multiExpr
	inputNumber  int
	physicalCost Cost
	inputCosts   []Cost
	initialized  bool
}

func (t *optimizeInputs) perform(opt *Optimizer) {
	if !t.initialized {
		t.initCosts(opt)
	}
	for t.inputNumber < len(t.mexpr.inputs) {
		inputGroup := opt.ss.groups[t.mexpr.inputs[t.inputNumber]]
		if inputGroup.winner != nil {
			t.inputCosts[t.inputNumber] = inputGroup.winner.cost
		} else {
			opt.pushTask(t)
			opt.pushTask(&optimizeGroup{inputGroup.id})
			return
		}
		t.inputNumber++
	}
	g := opt.ss.groups[t.mexpr.parent]
	costSoFar := t.costSoFar()
	if g.winner == nil || costSoFar < g.winner.cost {
		if opt.trace {
			println(fmt.Sprintf("winner group:%d %s cost:%f", g.id, t.mexpr.op.String(), costSoFar))
		}
		g.winner = &winner{t.mexpr, costSoFar}
	}
}

func (t *optimizeInputs) initCosts(opt *Optimizer) {
	g := opt.ss.groups[t.mexpr.parent]
	inputs := make([]logicalCost, len(t.mexpr.inputs))
	for i, gid := range t.mexpr.inputs {
		inputs[i] = opt.ss.groups[gid].logicalCost
	}
	t.physicalCost = t.mexpr.op.physicalCost(g.logicalCost, inputs)
	t.inputCosts = make([]Cost, len(t.mexpr.inputs))
	t.initialized = true
}

func (t *optimizeInputs) costSoFar() Cost {
	cost := t.physicalCost
	for _, inputCost := range t.inputCosts {
		cost += inputCost
	}
	return cost
}

func (t *optimizeInputs) String() string {
	return fmt.Sprintf("optimizeInputs group:%d %s %d", t.mexpr.parent, t.mexpr.op, t.inputNumber)
}
