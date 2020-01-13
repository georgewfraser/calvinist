package opt

import (
	"fmt"
	"math"

	"github.com/georgewfraser/calvinist/meta"
)

// Cost is a unitless measure of the cost of a query plan.
type Cost float64

const (
	blockSize       = 4096
	tupleSize       = 100
	costReadBlock   = 1
	costWriteBlock  = costReadBlock
	costCPUPred     = 0.0001
	costCPUEval     = costCPUPred
	costCPUApply    = costCPUPred * 2
	costCPUCompMove = costCPUPred * 3
	costHashBuild   = costCPUPred
	costHashProbe   = costCPUPred
	costArrayBuild  = costCPUPred
	costArrayProbe  = costCPUPred
)

func (cost Cost) String() string {
	if cost == math.MaxFloat64 {
		return "Inf"
	}
	return fmt.Sprintf("%e", cost)
}

// computeLowerBoundCost estimates a minimum possible physical cost for mexpr,
// based on a hypothetical idealized query plan that only has to pay
// the cost of joins and reading from disk.
func computeLowerBoundCost(stats meta.Stats, mexpr *multiExpr, g group) Cost {
	var total Cost
	// TODO estimate a lower-bound for joins
	total += fetchingCost(stats, g.props)
	return total
}

func fetchingCost(stats meta.Stats, cost logicalProps) Cost {
	var total Cost
	tableMaxCuCard := tableMaxCuCards(stats, cost)
	for table := range tableMaxCuCard {
		total += Cost(tableMaxCuCard[table] * costReadBlock)
	}
	return total
}

func tableMaxCuCards(stats meta.Stats, cost logicalProps) map[string]int64 {
	max := make(map[string]int64)
	for _, c := range cost.schema {
		if cost.columnUniqueCardinality[*c.ColumnId] >= max[*c.TableName] {
			max[*c.TableName] = cost.columnUniqueCardinality[*c.ColumnId]
		}
	}
	return max
}
