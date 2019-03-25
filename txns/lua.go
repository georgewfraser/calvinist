package txns

import (
	"github.com/Azure/golua/lua"
	"github.com/Azure/golua/std"
)

type pseudoTable struct {
	name  string
	state *lua.State
}

func (table pseudoTable) Index(key lua.Value) (lua.Value, error) {
	println("get", table.name, "[", key.String(), "]")
	return lua.ValueOf(table.state, "Get"+key.String()), nil
}

func (table pseudoTable) SetIndex(key, value lua.Value) error {
	println("set", table.name, "[", key.String(), "] = ", value.String())
	return nil
}

func Lua(src string, tables ...string) {
	state := lua.NewState(lua.WithTrace(false), lua.WithVerbose(false))
	for _, name := range tables {
		state.Push(pseudoTable{
			name:  name,
			state: state,
		})
		state.SetGlobal(name)
	}
	defer state.Close()
	std.Open(state)
	err := state.ExecText(src)
	if err != nil {
		panic(err)
	}
}
