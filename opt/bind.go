package opt

// pattern represents a tree of `OperatorType`.
// For example, (LogicalFilter (LogicalJoin (Leaf) (Leaf))).
// We use pattern when applying transformation `rule` objects to `multiExpr` multi-expressions.
// Because multi-expressions can contain a *set* of equivalent `group`s at each node in the tree,
// there is a combinatorial explosion of possible instantiations of a `multiExpr` into `OperatorExpr`s.
// We use pattern to limit this combinatorial exploson to `OperatorExpr`s that actually match.
type pattern struct {
	op     OperatorType
	inputs []pattern
}

func makePattern(op OperatorType, inputs ...pattern) pattern {
	return pattern{op, inputs}
}

// bind generates all OperatorExpr instantiations of a multi-expression that match a pattern.
func (pat pattern) bind(mexpr *multiExpr, ss *sspace) []OperatorExpr {
	group := ss.groups[mexpr.parent]
	if pat.op == LeafType {
		leaf := OperatorExpr{Leaf{mexpr.parent}, nil, &group.props}
		return []OperatorExpr{leaf}
	}
	if mexpr.op.Type() != pat.op {
		return nil
	}
	if len(mexpr.inputs) != len(pat.inputs) {
		return nil
	}
	inputs := pat.bindChildren(mexpr, ss)
	combos := combinations(inputs)
	result := make([]OperatorExpr, len(combos))
	for i, inputs := range combos {
		result[i] = OperatorExpr{mexpr.op, inputs, &group.props}
	}
	return result
}

func (pat pattern) bindChildren(mexpr *multiExpr, ss *sspace) [][]OperatorExpr {
	inputs := make([][]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		pat := pat.inputs[i]
		for _, mexpr := range ss.groups[gid].logical {
			inputs[i] = append(inputs[i], pat.bind(mexpr, ss)...)
		}
	}
	return inputs
}

func combinations(inputs [][]OperatorExpr) [][]OperatorExpr {
	counters := make([]int, len(inputs))
	combos := make([][]OperatorExpr, countCombinations(inputs))
	for i := 0; i < len(combos); i++ {
		increment(counters, inputs)
		combos[i] = index(inputs, counters)
	}
	return combos
}

func countCombinations(inputs [][]OperatorExpr) int {
	count := 1
	for _, list := range inputs {
		count *= len(list)
	}
	return count
}

func increment(counters []int, inputs [][]OperatorExpr) {
	for i := range counters {
		counters[i]++
		if counters[i] < len(inputs[i]) {
			return
		}
		counters[i] = 0
	}
}

func index(inputs [][]OperatorExpr, js []int) []OperatorExpr {
	combo := make([]OperatorExpr, len(inputs))
	for i, j := range js {
		combo[i] = inputs[i][j]
	}
	return combo
}
