package opt

import "github.com/georgewfraser/calvinist/zetasql"

const (
	costCPURead     Cost = 0.00003 // cpu cost of reading one block from the disk
	costTouchCopy        = 0.00001 //cpu cost of copying one tuple to the next operator
	costCPUPred          = 0.00001 // cpu cost of evaluating one predicate
	costCPUApply         = 0.00002 // cpu cost of applying function on one attribute
	costCPUCompMove      = 0.00003 // cpu cost of comparing and moving tuples
	costHash             = 0.00002 // cpu cost of building hash table
	costHashProbe        = 0.00001 // cpu cost of finding hash bucket
	costIndexProbe       = 0.00001 // cpu cost of finding index
	costBF               = 100     // block factor of table file
	costIndexBF          = 1000    // block factor of index file
	costIO               = 0.03    // i/o cost of reading one block
	costBitBF            = 100000  // block factor of bit index file
)

func cardinality(table *zetasql.TableRefProto) int {
	// TODO
	return 1000000
}

func width(table *zetasql.TableRefProto) int {
	// TODO
	return 10
}

type logicalCost struct {
	cardinality int
}
