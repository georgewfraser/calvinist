package opt

import (
	"fmt"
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

func (cost Cost) String() string {
	if cost == math.MaxFloat64 {
		return "Inf"
	}
	return fmt.Sprintf("%e", cost)
}

type Stats struct {
	TableCardinality        map[string]int64
	ColumnUniqueCardinality map[string]int64
}

const defaultCardinality = 100

// computeLowerBoundCost estimates a minimum possible physical cost for mexpr,
// based on a hypothetical idealized query plan that only has to pay
// the cost of joins and copying tuples between operators.
func (stats Stats) computeLowerBoundCost(mexpr *multiExpr, g group) Cost {
	var total Cost
	// GET operator does not have a CopyOut cost
	if mexpr.op.Type() != LogicalGetType && mexpr.op.Type() != LogicalGetWithType {
		total += stats.touchCopyCost(g.props)
	}
	total += stats.fetchingCost(g.props)
	return total
}

func (stats Stats) cardinality(table *zetasql.TableRefProto) int64 {
	fromTable := stats.TableCardinality[*table.Name]
	if fromTable != 0 {
		return fromTable
	}
	return defaultCardinality
}

func (stats Stats) columnUniqueCardinality(column *zetasql.ResolvedColumnProto) int64 {
	fromColumn := stats.ColumnUniqueCardinality[fmt.Sprintf("%s.%s", *column.TableName, *column.Name)]
	if fromColumn != 0 {
		return fromColumn
	}
	fromTable := stats.TableCardinality[*column.TableName]
	if fromTable != 0 {
		return fromTable
	}
	return defaultCardinality
}

func (stats Stats) touchCopyCost(cost logicalProps) Cost {
	var total, min, max int64 = cost.cardinality, math.MaxInt64, 0
	// TODO this should be based on the query size, not the table size
	tableMaxCuCard := stats.tableMaxCuCards(cost)
	if len(tableMaxCuCard) == 0 {
		return Cost(0)
	}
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

func (stats Stats) fetchingCost(cost logicalProps) Cost {
	var total Cost
	tableMaxCuCard := stats.tableMaxCuCards(cost)
	tableWidth := tableWidths(cost.schema)
	for table := range tableMaxCuCard {
		total += Cost(tableMaxCuCard[table]*tableWidth[table]) * (costCPUReadWrite + costIO)
	}
	return total
}

func (stats Stats) tableMaxCuCards(cost logicalProps) map[string]int64 {
	max := make(map[string]int64)
	for _, c := range cost.schema {
		if cost.columnUniqueCardinality[*c.ColumnId] >= max[*c.TableName] {
			max[*c.TableName] = cost.columnUniqueCardinality[*c.ColumnId]
		}
	}
	return max
}

func tableWidths(schema Schema) map[string]int64 {
	widths := make(map[string]int64)
	for _, c := range schema {
		widths[*c.TableName] = widths[*c.TableName] + 1
	}
	return widths
}
