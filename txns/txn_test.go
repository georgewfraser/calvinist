package txns

import (
	"testing"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/kvs"
)

func TestHello(t *testing.T) {
	reads := []kvs.Row{
		kvs.Row{
			Table: "Test",
			Key:   lua.String("a"),
			Value: lua.Int(1),
		},
	}
	New(Hello).Execute(reads)
	// t.Fail()
}
