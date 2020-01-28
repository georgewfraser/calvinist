package opt

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Our implementation of tasks differs from Columbia/Cascades:
// we use ordinary functions and recursion rather than task objects and a stack of pending tasks.
// However, the logic and the order of invocation should be exactly the same.

func (opt *optimizer) optimizeGroup(gid groupID) {
	g := opt.ss.groups[gid]
	if prune && g.lowerBound >= g.upperBound || g.winner != nil {
		return
	}
	for _, mexpr := range g.physical {
		opt.optimizeInputs(mexpr)
	}
	for _, mexpr := range g.logical {
		opt.optimizeExpr(mexpr, false)
	}
}

func (opt *optimizer) optimizeExpr(mexpr *multiExpr, explore bool) {
	var promising todoList
	for _, rule := range opt.rules {
		// Have we already applied this rule to this multi-expression?
		if mexpr.fired.has(rule) {
			continue
		}
		// If we are exploring, rather than optimizing, skip physical expressions:
		if explore && rule.outputIsPhysical() {
			continue
		}
		// Does the pattern match the multi-expression?
		if rule.pattern().op != LeafType && rule.pattern().op != mexpr.op.Type() {
			continue
		}
		// Does the arity of the pattern match the multi-expression?
		if len(rule.pattern().inputs) != len(mexpr.inputs) {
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
		for i, inputPattern := range todo.rule.pattern().inputs {
			if len(inputPattern.inputs) > 0 {
				opt.exploreGroup(mexpr.inputs[i])
			}
		}
		opt.applyRule(todo.rule, mexpr, explore)
	}
}

type todo struct {
	promise int
	rule    rule
}
type todoList []todo

func (list todoList) Len() int           { return len(list) }
func (list todoList) Less(i, j int) bool { return list[i].promise > list[j].promise }
func (list todoList) Swap(i, j int)      { list[i], list[j] = list[j], list[i] }

func (opt *optimizer) applyRule(rule rule, mexpr *multiExpr, explore bool) {
	if mexpr.fired.has(rule) {
		return
	}
	for _, before := range rule.pattern().bind(mexpr, &opt.ss) {
		// Does this rule apply to this expr?
		if !rule.condition(before, opt.ss.cat) {
			continue
		}
		// Apply the rule:
		after, ok := rule.substitute(before, opt.ss.cat)
		if !ok {
			continue
		}
		newMexpr := opt.ss.addToGroup(after, mexpr.parent)
		// Do we already know about this substitution?
		if newMexpr == nil {
			continue
		}
		if verbose {
			var s strings.Builder
			s.WriteString(rule.String())
			s.WriteRune(':')
			s.WriteRune('\n')
			opt.ss.explain(newMexpr, 1, &s)
			println(s.String())
		}
		if newMexpr.op.Type().IsPhysical() {
			// If rule produced a physical implementation, cost the implementation:
			opt.optimizeInputs(newMexpr)
		} else {
			// If rule produced a new new logical expression, optimize it:
			opt.optimizeExpr(newMexpr, explore)
		}
	}
	mexpr.fired.set(rule)
}

func (opt *optimizer) exploreGroup(gid groupID) {
	g := opt.ss.groups[gid]
	if g.explored {
		return
	}
	for _, mexpr := range g.logical {
		opt.optimizeExpr(mexpr, true)
	}
	g.explored = true
}

func (opt *optimizer) optimizeInputs(mexpr *multiExpr) {
	// Initially, physicalCost is the actual physical cost of the operator at the head of the multi-expression,
	// and inputCosts are the total physical cost of the winning strategy for each input group.
	// If we don't yet have a winner for an inputGroup, we use the lower bound.
	// Thus, physicalCost + sum(inputCosts) = a lower-bound for the total cost of the best strategy for this group.
	physicalCost, inputCosts := opt.initCostsUsingLowerBound(mexpr)
	for i := range mexpr.inputs {
		if opt.stopEarly(mexpr, physicalCost, inputCosts) {
			return
		}
		// Optimize input group
		parentUpperBound := opt.ss.groups[mexpr.parent].upperBound
		localCostPlusOtherInputs := costSoFar(physicalCost, inputCosts) - inputCosts[i]
		inputGroup := opt.ss.groups[mexpr.inputs[i]]
		inputGroup.upperBound = parentUpperBound - localCostPlusOtherInputs
		opt.optimizeGroup(inputGroup.id)
		// If we failed to declare a winner, give up
		if inputGroup.winner == nil {
			return
		}
		inputCosts[i] = inputGroup.winner.cost
	}
	opt.tryToDeclareWinner(mexpr, physicalCost, inputCosts)
}

func (opt *optimizer) stopEarly(mexpr *multiExpr, physicalCost Cost, inputCosts []Cost) bool {
	lowerBound := costSoFar(physicalCost, inputCosts)
	upperBound := opt.ss.groups[mexpr.parent].upperBound
	stop := prune && lowerBound >= upperBound
	if verbose && stop {
		var s strings.Builder
		s.WriteString(fmt.Sprintf("Stop %d:%s %s >= %s", mexpr.parent, mexpr.op.String(), lowerBound, upperBound))
		println(s.String())
	}
	return stop
}

func (opt *optimizer) tryToDeclareWinner(mexpr *multiExpr, physicalCost Cost, inputCosts []Cost) {
	g := opt.ss.groups[mexpr.parent]
	costSoFar := costSoFar(physicalCost, inputCosts)
	newWinner := g.winner == nil || costSoFar < g.winner.cost
	if verbose {
		var s strings.Builder
		if newWinner {
			s.WriteString(fmt.Sprintf("Winner %d:%s:\n", mexpr.parent, costSoFar))
		} else {
			s.WriteString(fmt.Sprintf("Reject %d:%s:\n", mexpr.parent, costSoFar))
		}
		opt.ss.explain(mexpr, 1, &s)
		println(s.String())
	}
	if newWinner {
		g.winner = &winner{mexpr, costSoFar}
		g.upperBound = costSoFar
	}
}

func (opt *optimizer) initCostsUsingLowerBound(mexpr *multiExpr) (physicalCost Cost, inputCosts []Cost) {
	physicalCost = opt.ss.physicalCost(mexpr)
	inputCosts = make([]Cost, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		inputGroup := opt.ss.groups[gid]
		if inputGroup.winner != nil {
			inputCosts[i] = inputGroup.winner.cost
		} else {
			inputCosts[i] = inputGroup.lowerBound
		}
	}
	return
}

func costSoFar(physicalCost Cost, inputCosts []Cost) Cost {
	cost := physicalCost
	if physicalCost == math.MaxFloat64 {
		return math.MaxFloat64
	}
	for _, inputCost := range inputCosts {
		if inputCost == math.MaxFloat64 {
			return math.MaxFloat64
		}
		cost += inputCost
	}
	return cost
}
