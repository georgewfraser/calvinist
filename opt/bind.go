package opt

type pattern struct {
	op     OperatorType
	inputs []pattern
}

func makePattern(op OperatorType, inputs ...pattern) pattern {
	return pattern{op, inputs}
}

func bind(ss *sspace, mexpr *multiExpr, pat pattern) []OperatorExpr {
	if pat.op == LeafType {
		return []OperatorExpr{makeExpr(Leaf{mexpr.parent}, ss.groups[mexpr.parent].scope)}
	}
	if mexpr.op.Type() != pat.op {
		return nil
	}
	if len(mexpr.inputs) != len(pat.inputs) {
		return nil
	}
	inputs := bindChildren(ss, mexpr, pat)
	combos := combinations(inputs)
	result := make([]OperatorExpr, len(combos))
	scope := ss.groups[mexpr.parent].scope
	for i, inputs := range combos {
		result[i] = OperatorExpr{mexpr.op, scope, inputs}
	}
	return result
}

func bindChildren(ss *sspace, mexpr *multiExpr, pat pattern) [][]OperatorExpr {
	inputs := make([][]OperatorExpr, len(mexpr.inputs))
	for i, gid := range mexpr.inputs {
		pat := pat.inputs[i]
		for _, mexpr := range ss.groups[gid].logical {
			inputs[i] = append(inputs[i], bind(ss, mexpr, pat)...)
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
