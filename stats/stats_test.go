package stats

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

func TestUpdate(t *testing.T) {
	store := store.Mock()
	cat := meta.New(store)
	names := []tuple.Name{tuple.Name{Name: "id"}, tuple.Name{Name: "name"}}
	types := []tuple.Type{tuple.Type{Kind: tuple.INT64}, tuple.Type{Kind: tuple.STRING}}
	table := cat.CreateTable(meta.RootDatabase, "test_update", names, types, []int{0}, []int{0}, []int{})
	var key, value bytes.Buffer
	binary.Write(&key, binary.LittleEndian, table)
	types[0].Marshal(int64(1), &key)
	tuple.MarshalKey(1, &value)
	types[1].Marshal("one", &value)
	err := store.Set(key.Bytes(), value.Bytes())
	if err != nil {
		panic(err)
	}
	Update(store, table)
	card := cat.Cardinality(table)
	if card != 1 {
		t.Error(card)
	}
}
