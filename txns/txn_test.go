package txns

import (
	"testing"
)

func TestHello(t *testing.T) {
	reads := []Row{}
	New(Hello).Execute(reads)
	// t.Fail()
}
