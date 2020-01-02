package opt

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type task interface {
	perform(*Optimizer)
	explain(*sspace) string
	format(*sspace) string
}

type optimizeGroup struct {
	gid groupID
}

func (t *optimizeGroup) perform(opt *Optimizer) {
	g := opt.ss.groups[t.gid]
	if prune && g.lowerBound >= g.upperBound || g.winner != nil {
		if verbose {
			println("\tstop expanding", t.gid, "because lower bound", g.lowerBound, ">=", g.upperBound)
		}
		return
	}
	for _, mexpr := range g.logical {
		opt.pushTask(&optimizeExpr{mexpr, false})
	}
	for _, mexpr := range g.physical {
		opt.pushTask(&optimizeInputs{mexpr: mexpr})
	}
}

func (t *optimizeGroup) format(ss *sspace) string {
	return fmt.Sprintf("optimizeGroup %d", t.gid)
}

func (t *optimizeGroup) explain(ss *sspace) string {
	var s strings.Builder
	s.WriteString(t.format(ss))
	s.WriteRune('\n')
	ss.explain(ss.canonical(t.gid), 1, &s)
	return s.String()
}

type optimizeExpr struct {
	mexpr   *multiExpr
	explore bool
}

func (t *optimizeExpr) perform(opt *Optimizer) {
	var promising todoList
	for _, rule := range allRulesList {
		// Is this rule active?
		if !opt.rules.has(rule) {
			continue
		}
		// Have we already applied this rule to this multi-expression?
		if t.mexpr.fired.has(rule) {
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
	// Enqueue apply-rule tasks. Tasks are performed last-in-first-out,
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

func (t *optimizeExpr) format(ss *sspace) string {
	if t.explore {
		return fmt.Sprintf("optimizeExpr (explore) %d", t.mexpr.parent)
	}
	return fmt.Sprintf("optimizeExpr %d", t.mexpr.parent)
}

func (t *optimizeExpr) explain(ss *sspace) string {
	return t.format(ss)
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
	if t.mexpr.fired.has(t.rule) {
		return
	}
	for _, before := range t.rule.pattern().bind(t.mexpr, &opt.ss) {
		// Refuse to create physical plans with correlated subqueries:
		if t.rule.outputIsPhysical() && before.correlated() {
			if verbose {
				var s strings.Builder
				s.WriteString("X correlated\n")
				before.explain(&opt.ss, 1, &s)
				println(s.String())
			}
			continue
		}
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
		if verbose {
			var s strings.Builder
			s.WriteString("* transform ")
			s.WriteString(t.rule.String())
			g := opt.ss.groups[t.mexpr.parent]
			s.WriteString(fmt.Sprintf(" %d", g.id))
			if g.upperBound == math.MaxFloat64 {
				s.WriteString(fmt.Sprintf(" [%e, Inf]", g.lowerBound))
			} else {
				s.WriteString(fmt.Sprintf(" [%e, %e]", g.lowerBound, g.upperBound))
			}
			s.WriteRune('\n')
			before.explain(&opt.ss, 1, &s)
			s.WriteRune('\n')
			after.explain(&opt.ss, 1, &s)
			println(s.String())
		}
		if newMexpr.op.Type().IsPhysical() {
			// If rule produced a physical implementation, cost the implementation:
			opt.pushTask(&optimizeInputs{mexpr: newMexpr})
		} else {
			// If rule produced a new new logical expression, optimize it:
			opt.pushTask(&optimizeExpr{newMexpr, t.explore})
		}
	}
	t.mexpr.fired.set(t.rule)
}

func (t *applyRule) format(ss *sspace) string {
	var s strings.Builder
	s.WriteString("applyRule")
	if t.explore {
		s.WriteString(" (explore)")
	}
	s.WriteRune(' ')
	s.WriteString(t.rule.String())
	s.WriteString(fmt.Sprintf(" %d:", t.mexpr.parent))
	s.WriteString(t.mexpr.op.String())
	for _, i := range t.mexpr.inputs {
		s.WriteString(fmt.Sprintf(" %d", i))
	}
	return s.String()
}

func (t *applyRule) explain(ss *sspace) string {
	return t.format(ss)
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

func (t *exploreGroup) format(ss *sspace) string {
	return fmt.Sprintf("exploreGroup %d", t.gid)
}

func (t *exploreGroup) explain(ss *sspace) string {
	return t.format(ss)
}

type optimizeInputs struct {
	mexpr        *multiExpr
	inputNumber  int
	physicalCost Cost
	inputCosts   []Cost
	initialized  bool
	recursive    bool
}

func (t *optimizeInputs) perform(opt *Optimizer) {
	if !t.initialized {
		t.initCosts(opt)
	}
	if t.stopEarly(opt) {
		return
	}
	if t.nextInput(opt) {
		return
	}
	t.tryToDeclareWinner(opt)
}

func (t *optimizeInputs) stopEarly(opt *Optimizer) bool {
	costSoFar := t.costSoFar()
	g := opt.ss.groups[t.mexpr.parent]
	if prune && costSoFar >= g.upperBound {
		if verbose {
			println(fmt.Sprintf("\tstop expanding %d:%s because cost so far %e >= %e", t.mexpr.parent, t.mexpr.op.String(), costSoFar, g.upperBound))
		}
		return true
	}
	return false
}

func (t *optimizeInputs) nextInput(opt *Optimizer) bool {
	for t.inputNumber < len(t.mexpr.inputs) {
		inputGroup := opt.ss.groups[t.mexpr.inputs[t.inputNumber]]
		if inputGroup.winner != nil {
			t.inputCosts[t.inputNumber] = inputGroup.winner.cost
			t.recursive = false
			t.inputNumber++
			continue
		}
		// Have I returned from optimizeGroup task without creating a winner?
		if t.recursive {
			return true
		}
		// Recursively call myself after optimizing group inputNumber
		t.recursive = true
		opt.pushTask(t)
		// But first, optimize group inputNumber
		g := opt.ss.groups[t.mexpr.parent]
		inputGroup.upperBound = g.upperBound - t.costSoFar() + t.inputCosts[t.inputNumber]
		opt.pushTask(&optimizeGroup{inputGroup.id})
		return true
	}
	return false
}

func (t *optimizeInputs) tryToDeclareWinner(opt *Optimizer) {
	g := opt.ss.groups[t.mexpr.parent]
	costSoFar := t.costSoFar()
	if g.winner == nil || costSoFar < g.winner.cost {
		g.winner = &winner{t.mexpr, costSoFar}
		g.upperBound = costSoFar
		if verbose {
			var s strings.Builder
			s.WriteString(fmt.Sprintf("@ winner in %d\n", t.mexpr.parent))
			opt.ss.explain(opt.ss.canonical(opt.ss.root), 1, &s)
			println(s.String())
		}
	} else if verbose {
		var s strings.Builder
		s.WriteString(fmt.Sprintf("X cost %d:%s [%e] >= cost %d:%s [%e]\n", g.id, t.mexpr.op.String(), costSoFar, g.id, g.winner.plan.op.String(), g.winner.cost))
		opt.ss.explain(t.mexpr, 1, &s)
		println(s.String())
	}
}

func (t *optimizeInputs) initCosts(opt *Optimizer) {
	// Calculate local physicalCost
	output := opt.ss.groups[t.mexpr.parent].props
	inputs := make([]logicalProps, len(t.mexpr.inputs))
	for i, gid := range t.mexpr.inputs {
		inputs[i] = opt.ss.groups[gid].props
	}
	t.physicalCost = t.mexpr.op.physicalCost(output, inputs)
	// Initialize inputCosts with lower-bounds
	t.inputCosts = make([]Cost, len(t.mexpr.inputs))
	for i, gid := range t.mexpr.inputs {
		t.inputCosts[i] = opt.ss.groups[gid].lowerBound
	}
	t.initialized = true
}

func (t *optimizeInputs) costSoFar() Cost {
	cost := t.physicalCost
	for _, inputCost := range t.inputCosts {
		cost += inputCost
	}
	return cost
}

func (t *optimizeInputs) format(ss *sspace) string {
	return fmt.Sprintf("optimizeInputs %d:%s (%d/%d)", t.mexpr.parent, t.mexpr.op.String(), t.inputNumber, len(t.mexpr.inputs))
}

func (t *optimizeInputs) explain(ss *sspace) string {
	return t.format(ss)
}
