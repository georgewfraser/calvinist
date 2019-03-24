package txns

import (
	"github.com/Azure/golua/lua"
	"github.com/Azure/golua/std"
)

func Lua(src string, globals map[string]interface{}) {
	state := lua.NewState(lua.WithTrace(false), lua.WithVerbose(false))
	for name, value := range globals {
		state.Push(value)
		state.SetGlobal(name)
	}
	defer state.Close()
	std.Open(state)
	err := state.ExecText(src)
	if err != nil {
		panic(err)
	}
}
