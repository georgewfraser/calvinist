package opt

import (
	"math"

	"github.com/georgewfraser/calvinist/zetasql"
)

// Cost is a unitless measure of the cost of a query plan.
type Cost float64

const (
	// cpu cost of reading or writing one block from the disk
	costCPUReadWrite Cost = 0.00003
	// cpu cost of copying one tuple to the next operator
	costTouchCopy = 0.00001
	// cpu cost of evaluating one predicate
	costCPUPred = 0.00001
	// cpu cost of applying function on one attribute
	costCPUApply = 0.00002
	// cpu cost of comparing and moving tuples
	costCPUCompMove = 0.00003
	// cpu cost of building hash table
	costHashBuild = 0.00002
	// cpu cost of finding hash bucket
	costHashProbe = 0.00001
	// cpu cost of finding index
	costIndexProbe = 0.00001
	// block factor of table file
	costBF = 100
	// block factor of index file
	costIndexBF = 1000
	// i/o cost of reading or writing one block
	costIO = 0.03
	// block factor of bit index file
	costBitBF = 100000
)

var globalStats map[string]int64 = make(map[string]int64)

func cardinality(table *zetasql.TableRefProto) int64 {
	// Pseudo-tables corresponding to intermediate subqueries are assigned a cardinality of 0
	return globalStats[*table.Name]
}

func columnUniqueCardinality(column *zetasql.ResolvedColumnProto) int64 {
	// Pseudo-tables corresponding to intermediate subqueries are assigned a cardinality of 0
	return globalStats[*column.TableName]
}

func touchCopyCost(cost logicalProps) Cost {
	var total, min, max int64 = cost.cardinality, math.MaxInt64, 0
	tableMaxCuCard := tableMaxCuCards(cost.schema)
	for _, card := range tableMaxCuCard {
		if card < min {
			min = card
		}
		if card > max {
			max = card
		}
		total += card
	}
	total -= min
	total -= max
	return Cost(total) * costTouchCopy
}

func fetchingCost(cost logicalProps) Cost {
	var total Cost
	tableMaxCuCard := tableMaxCuCards(cost.schema)
	tableWidth := tableWidths(cost.schema)
	for table := range tableMaxCuCard {
		total += Cost(tableMaxCuCard[table]*tableWidth[table]) * (costCPUReadWrite + costIO)
	}
	return total
}

func tableMaxCuCards(scope Scope) map[string]int64 {
	max := make(map[string]int64)
	for _, c := range scope {
		if columnUniqueCardinality(c) > max[*c.TableName] {
			max[*c.TableName] = columnUniqueCardinality(c)
		}
	}
	return max
}

func tableWidths(scope Scope) map[string]int64 {
	widths := make(map[string]int64)
	for _, c := range scope {
		widths[*c.TableName] = widths[*c.TableName] + 1
	}
	return widths
}
