package txns

import (
	"testing"

	"github.com/Azure/golua/lua"
)

func TestHello(t *testing.T) {
	reads := []Row{
		Row{
			Table: "Test",
			Key:   lua.String("a"),
			Value: lua.Int(1),
		},
	}
	New(Hello).Execute(reads)
	// t.Fail()
}
