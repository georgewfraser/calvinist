package txns

import (
	"testing"

	"github.com/georgewfraser/hobbes/kvs"
)

func TestHello(t *testing.T) {
	reads := []kvs.Row{}
	New(Hello).Execute(reads)
	// t.Fail()
}
