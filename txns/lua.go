package txns

import (
	"fmt"

	"github.com/Azure/golua/lua"
	"github.com/Azure/golua/std"
	"github.com/georgewfraser/hobbes/kvs"
)

type pseudoTable struct {
	reads   map[lua.Value]lua.Value
	writes  []kvs.Row
	state   *lua.State
	version int64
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
	table.writes = append(table.writes, kvs.Row{
		Key:      key,
		Value:    value,
		Modified: table.version,
	})
	// Modify in-memory copy of readset, so that I read my own writes
	table.reads[key] = value

	return nil
}

func execute(src string, reads map[lua.Value]lua.Value) (writes []kvs.Row, aborted bool) {
	state := lua.NewState(lua.WithTrace(false), lua.WithVerbose(false))
	defer state.Close()
	std.Open(state)
	// Create a single table named 'Test'
	test := pseudoTable{
		reads: reads,
		state: state,
	}
	state.Push(&test)
	state.SetGlobal("Test")
	err := state.ExecText(src)
	if err != nil {
		panic(err)
	}
	return test.writes, false
}

func Simple(value interface{}) lua.Value {
	switch value := value.(type) {
	case float64:
		return lua.Float(value)
	case float32:
		return lua.Float(float64(value))
	case string:
		return lua.String(value)
	case int64:
		return lua.Int(value)
	case int32:
		return lua.Int(int64(value))
	case int:
		return lua.Int(int64(value))
	case bool:
		return lua.Bool(value)
	case lua.Value:
		return value
	case nil:
		return lua.Nil(1)
	default:
		panic(fmt.Sprint(value, "is not Simple"))
	}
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
				Since: Simple("a"),
				Until: Simple("c"),
			},
		}
	case ReadWriteBC:
		return []Range{
			Range{
				Since: Simple("b"),
				Until: Simple("d"),
			},
		}
	case ReadWriteCD:
		return []Range{
			Range{
				Since: Simple("c"),
				Until: Simple("e"),
			},
		}
	case Hello:
		return []Range{
			Range{
				Since: Simple("a"),
				Until: Simple("b"),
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
