package opt

type rewrite struct {
	ss      sspace
	rules   []rule
	winners map[groupID]OperatorExpr
}

func (opt *rewrite) bottomUpRewrite(mexpr *multiExpr) OperatorExpr {
	if opt.winners == nil {
		opt.winners = make(map[groupID]OperatorExpr)
	}
	if winner, ok := opt.winners[mexpr.parent]; ok {
		return winner
	}
	// Optimize inputs first
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		mexpr := opt.ss.groups[gid].logical[0]
		inputs[i] = opt.bottomUpRewrite(mexpr)
	}
	// Optimize expr
	for _, rule := range opt.rules {
		// Does the pattern match the multi-expression?
		if rule.pattern().op != LeafType && rule.pattern().op != mexpr.op.Type() {
			continue
		}
		// Does the arity of the pattern match the multi-expression?
		if len(rule.pattern().inputs) != len(mexpr.inputs) {
			continue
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
			// Abandon previous mexpr
			return opt.bottomUpRewrite(newMexpr)
		}
	}
	// Record winner
	props := &opt.ss.groups[mexpr.parent].props
	winner := OperatorExpr{mexpr.op, inputs, props}
	opt.winners[mexpr.parent] = winner
	return winner
}

func (opt *rewrite) topDownRewrite(mexpr *multiExpr) OperatorExpr {
	if opt.winners == nil {
		opt.winners = make(map[groupID]OperatorExpr)
	}
	if winner, ok := opt.winners[mexpr.parent]; ok {
		return winner
	}
	// Optimize expr first
	for _, rule := range opt.rules {
		// Does the pattern match the multi-expression?
		if rule.pattern().op != LeafType && rule.pattern().op != mexpr.op.Type() {
			continue
		}
		// Does the arity of the pattern match the multi-expression?
		if len(rule.pattern().inputs) != len(mexpr.inputs) {
			continue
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
			// Abandon previous mexpr
			return opt.topDownRewrite(newMexpr)
		}
	}
	// Optimize inputs
	inputs := make([]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		mexpr := opt.ss.groups[gid].logical[0]
		inputs[i] = opt.topDownRewrite(mexpr)
	}
	// Record winner
	props := &opt.ss.groups[mexpr.parent].props
	winner := OperatorExpr{mexpr.op, inputs, props}
	opt.winners[mexpr.parent] = winner
	return winner
}
