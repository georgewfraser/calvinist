package opt

type bottomUpRewrite struct {
	ss    sspace
	rules []rule
	goal  func(OperatorExpr) bool
}

func (opt *bottomUpRewrite) rewriteGroup(gid groupID) {
	g := opt.ss.groups[gid]
	if g.explored {
		return
	}
	// Optimize inputs first
	mexpr := g.logical[0]
	for _, gid := range mexpr.inputs {
		opt.rewriteGroup(gid)
	}
	// Optimize current expression
	for _, rule := range opt.rules {
		if mexpr.fired.has(rule) {
			return
		}
		// Does the pattern match the multi-expression?
		if rule.pattern().op != LeafType && rule.pattern().op != mexpr.op.Type() {
			continue
		}
		// Does the arity of the pattern match the multi-expression?
		if len(rule.pattern().inputs) != len(mexpr.inputs) {
			continue
		}
		opt.applyRule(rule, mexpr)
	}
	opt.tryDeclareWinner(gid)
	g.explored = true
}

func (opt *bottomUpRewrite) applyRule(rule rule, mexpr *multiExpr) {
	for _, before := range rule.pattern().bind(mexpr, &opt.ss) {
		// Does this rule apply to this expr?
		if !rule.condition(before) {
			continue
		}
		// Apply the rule:
		after, ok := rule.substitute(before)
		if !ok {
			continue
		}
		newMexpr := opt.ss.addToGroup(after, mexpr.parent)
		// Do we already know about this substitution?
		if newMexpr == nil {
			continue
		}
		// Rewrite any newly-created inputs
		for _, gid := range newMexpr.inputs {
			opt.rewriteGroup(gid)
		}
	}
	mexpr.fired.set(rule)
}

func (opt *bottomUpRewrite) tryDeclareWinner(gid groupID) {
	for _, mexpr := range opt.ss.groups[gid].logical {
		if opt.achievedGoal(mexpr) {
			opt.setWinner(mexpr)
			return
		}
	}
}

func (opt *bottomUpRewrite) achievedGoal(mexpr *multiExpr) bool {
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		g := opt.ss.groups[gid]
		if g.winner == nil {
			return false
		}
		inputs[i] = makeExpr(Leaf{gid})
		inputs[i].props = &g.props
	}
	props := &opt.ss.groups[mexpr.parent].props
	expr := OperatorExpr{mexpr.op, inputs, props}
	return opt.goal(expr)
}

func (opt *bottomUpRewrite) setWinner(mexpr *multiExpr) {
	opt.ss.groups[mexpr.parent].winner = &winner{mexpr, Cost(0)}
}
