package txns

import (
	"testing"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/meta"
	"github.com/georgewfraser/hobbes/storage"
)

func TestWriteAB(t *testing.T) {
	Write0a.Execute(nil)
}

func TestFindSlot0Keys(t *testing.T) {
	var test storage.Key
	test.Table = 1
	catalog := meta.Connect(config.Default.Store)
	i := int('a')
	found := 0
	for found < 4 {
		s := string(rune(i))
		test.Key = []byte(s)
		if catalog.Partition(test, config.Default.Partitions) == 1 {
			println(s)
			found++
		}
		i++
	}
}
