package stats

import (
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

func TestUpdate(t *testing.T) {
	store := store.Mock()
	cat := meta.New(store)
	names := tuple.Names{tuple.Name{Name: "id"}, tuple.Name{Name: "name"}}
	types := tuple.Schema{tuple.Column{Type: tuple.INT64}, tuple.Column{Type: tuple.STRING}}
	table := cat.CreateTable(meta.RootDatabase, "test_update", names, types, []int{0}, []int{0}, []int{})
	key := types[0:1].Marshal(int64(1))
	value := types[1:2].Marshal("one")
	err := store.Set(key, value)
	if err != nil {
		panic(err)
	}
	Update(store, table)
	card := cat.Cardinality(table)
	if card != 1 {
		t.Error(card)
	}
}
