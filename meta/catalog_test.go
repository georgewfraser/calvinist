package meta

import (
	"testing"

	"github.com/georgewfraser/calvinist/store"
)

func TestStore(t *testing.T) {
	store := store.Mock()
	store.Set([]byte("foo"), []byte("bar"))
	value, _ := store.Get([]byte("foo"))
	bar := string(value)
	if bar != "bar" {
		t.Error(bar)
	}
}

func TestCatalog(t *testing.T) {
	store := store.Mock()
	cat := New(store)

	t.Run("Database", func(t *testing.T) {
		cat.CreateDatabase("db")
		if db := cat.Database("db"); db != 0 {
			t.Error(db)
		}
	})

	t.Run("Table", func(t *testing.T) {
		cat.CreateTable([]string{"db", "table"}, []Column{Column{"column", INT64, false}}, []int{0}, []int{0}, []int{})
		if table := cat.Table("db", "table"); table != 0 {
			t.Error(table)
		}
		if column := cat.Column(0, "column"); column != 0 {
			t.Error(column)
		}
	})

	t.Run("Table2", func(t *testing.T) {
		cat.CreateTable([]string{"db", "table2"}, []Column{Column{"column", INT64, false}}, []int{0}, []int{0}, []int{})
		cat.Table("db", "table2")
	})
}
