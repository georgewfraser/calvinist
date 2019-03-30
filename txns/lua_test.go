package txns

import (
	"testing"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
)

type TestTable map[lua.Value]lua.Value

func (test TestTable) Get(table string, key lua.Value) lua.Value {
	if table != "Test" {
		panic(table)
	}
	return test[key]
}

func (test TestTable) Range(table string, since, until lua.Value) []kvs.Row {
	if table != "Test" {
		panic(table)
	}
	var result []kvs.Row
	for key, value := range test {
		if LessEq(since, key) && Less(key, until) {
			result = append(result, kvs.Row{
				Table: table,
				Key:   key,
				Value: value,
			})
		}
	}
	return result
}

func TestHello(t *testing.T) {
	test := TestTable(map[lua.Value]lua.Value{
		lua.String("a"): lua.String("Hello, world!"),
	})
	Execute(`print(Test["a"])`, test)
	// t.Fail()
}
