package txns

import (
	"fmt"

	"github.com/Azure/golua/lua"
	"github.com/Azure/golua/std"
	"github.com/georgewfraser/hobbes/kvs"
)

type pseudoTable struct {
	name   string
	reads  map[lua.Value]lua.Value
	writes *[]kvs.Row
}

func (table *pseudoTable) Index(key lua.Value) (lua.Value, error) {
	value, present := table.reads[key]
	if !present {
		panic(fmt.Sprint("key", key, "not present"))
	}
	return value, nil
}

func (table *pseudoTable) SetIndex(key, value lua.Value) error {
	// Buffered writes will get flushed if transaction commits
	*table.writes = append(*table.writes, kvs.Row{
		Table:    table.name,
		Key:      key,
		Value:    value,
		Modified: -1,
	})
	// Modify in-memory copy of readset, so that I read my own writes
	table.reads[key] = value

	return nil
}

func asMap(reads []kvs.Row) map[lua.Value]lua.Value {
	acc := map[lua.Value]lua.Value{}
	for _, row := range reads {
		acc[row.Key] = row.Value
	}
	return acc
}

func execute(src string, reads []kvs.Row) ([]kvs.Row, bool) {
	// Create a new interpreter
	state := lua.NewState(lua.WithTrace(false), lua.WithVerbose(false))
	defer state.Close()
	std.Open(state)
	// Identify all tables in the read and write set
	distinctTables := map[string]bool{}
	for _, r := range analyzeReads(src) {
		distinctTables[r.Table] = true
	}
	for _, r := range analyzeWrites(src) {
		distinctTables[r.Table] = true
	}
	// Create tables in the global scope
	var writes []kvs.Row
	globals := map[string]*pseudoTable{}
	for table := range distinctTables {
		if table == "" {
			panic("table name is empty")
		}
		globals[table] = &pseudoTable{
			name:   table,
			reads:  map[lua.Value]lua.Value{},
			writes: &writes,
		}
	}
	// Populate tables with reads
	for _, row := range reads {
		globals[row.Table].reads[row.Key] = row.Value
	}
	// Add tables to global scope
	for _, table := range globals {
		state.Push(table)
		state.SetGlobal(table.name)
	}
	// Execute against the tables in the read set
	err := state.ExecText(src)
	if err != nil {
		panic(err)
	}
	return writes, false
}

const ReadWriteAB = `Test["a"] = "A"; Test["b"] = "B"; print(Test["a"]); print(Test["b"])`
const ReadWriteBC = `Test["b"] = "B"; Test["c"] = "C"; print(Test["b"]); print(Test["c"])`
const ReadWriteCD = `Test["c"] = "C"; Test["d"] = "D"; print(Test["c"]); print(Test["d"])`
const Hello = `Test["a"] = "Hello, world!"; print(Test["a"])`

func analyzeReads(src string) []Range {
	// TODO
	switch src {
	case ReadWriteAB:
		return []Range{
			Range{
				Table: "Test",
				Since: lua.String("a"),
				Until: lua.String("c"),
			},
		}
	case ReadWriteBC:
		return []Range{
			Range{
				Table: "Test",
				Since: lua.String("b"),
				Until: lua.String("d"),
			},
		}
	case ReadWriteCD:
		return []Range{
			Range{
				Table: "Test",
				Since: lua.String("c"),
				Until: lua.String("e"),
			},
		}
	case Hello:
		return []Range{
			Range{
				Table: "Test",
				Since: lua.String("a"),
				Until: lua.String("b"),
			},
		}
	default:
		panic("don't know transaction " + src)
	}
}

func analyzeWrites(src string) []Range {
	// TODO
	return analyzeReads(src)
}
