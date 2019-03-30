package txns

import (
	"github.com/Azure/golua/lua"
	"github.com/Azure/golua/std"
	"github.com/georgewfraser/hobbes/kvs"
)

// Read allows an executing transaction to get values from a backing key-value store.
type Read interface {
	Get(table string, key lua.Value) lua.Value
	Range(table string, since, until lua.Value) []kvs.Row
}

type global struct {
	state  *lua.State
	read   Read
	writes *[]kvs.Row
}

func (g global) Index(key lua.Value) (lua.Value, error) {
	goTable := &table{
		name:   key.String(),
		global: g,
	}
	luaTable := lua.ValueOf(g.state, goTable)
	return luaTable, nil
}

type table struct {
	name   string
	global global
}

func (table *table) Index(key lua.Value) (lua.Value, error) {
	value := table.global.read.Get(table.name, key)
	return value, nil
}

func (table *table) SetIndex(key, value lua.Value) error {
	// Buffered writes will get flushed if transaction commits
	*table.global.writes = append(*table.global.writes, kvs.Row{
		Table:    table.name,
		Key:      key,
		Value:    value,
		Modified: -1,
	})
	// Modify in-memory copy of readset, so that I read my own writes
	// TODO

	return nil
}

func asMap(reads []kvs.Row) map[lua.Value]lua.Value {
	acc := map[lua.Value]lua.Value{}
	for _, row := range reads {
		acc[row.Key] = row.Value
	}
	return acc
}

// Execute runs a lua transaction against a key-value store.
func Execute(src string, read Read) ([]kvs.Row, bool) {
	// Create a new interpreter
	state := lua.NewState(lua.WithTrace(false), lua.WithVerbose(false))
	defer state.Close()
	std.Open(state)
	// Create tables in the global scope
	var writes []kvs.Row
	// state.PushGlobals()
	state.Push(global{
		state:  state,
		read:   read,
		writes: &writes,
	})
	state.SetGlobal("globals")
	state.ExecText(`setmetatable(_G, getmetatable(globals))`)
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

func Reads(src string) []Range {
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

func Writes(src string) []Range {
	// TODO
	return Reads(src)
}
