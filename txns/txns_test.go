package txns

import (
	"testing"

	"github.com/georgewfraser/hobbes/kvs"
)

type TestTable map[string][]byte

func (test TestTable) Get(table string, key []byte) []byte {
	if table != "Test" {
		panic(table)
	}
	return test[string(key)]
}

func (test TestTable) Range(table string, since, until []byte) []kvs.Row {
	if table != "Test" {
		panic(table)
	}
	var result []kvs.Row
	for key, value := range test {
		if LessEq(since, []byte(key)) && Less([]byte(key), until) {
			result = append(result, kvs.Row{
				Table: table,
				Key:   []byte(key),
				Value: value,
			})
		}
	}
	return result
}

func TestHello(t *testing.T) {
	test := TestTable(map[string][]byte{
		"a": []byte("Hello, world!"),
	})
	Execute(Hello, test)
}
