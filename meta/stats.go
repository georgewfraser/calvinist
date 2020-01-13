package meta

import (
	"fmt"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Stats struct {
	tableCardinality        map[string]int64
	columnUniqueCardinality map[string]int64
}

const defaultCardinality = 100

func (stats Stats) Cardinality(table *zetasql.TableRefProto) int64 {
	fromTable := stats.tableCardinality[*table.Name]
	if fromTable != 0 {
		return fromTable
	}
	return defaultCardinality
}

func (stats Stats) ColumnUniqueCardinality(column *zetasql.ResolvedColumnProto) int64 {
	fromColumn := stats.columnUniqueCardinality[fmt.Sprintf("%s.%s", *column.TableName, *column.Name)]
	if fromColumn != 0 {
		return fromColumn
	}
	fromTable := stats.tableCardinality[*column.TableName]
	if fromTable != 0 {
		return fromTable
	}
	return defaultCardinality
}
