package meta

import (
	"reflect"
	"testing"

	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

var mockStore = store.Mock()
var cat = New(mockStore)

func TestStore(t *testing.T) {
	mockStore.Set([]byte("foo"), []byte("bar"))
	value, _ := mockStore.Get([]byte("foo"))
	bar := string(value)
	if bar != "bar" {
		t.Error(bar)
	}
}

func TestDatabase(t *testing.T) {
	db := cat.CreateDatabase("test_database")
	if found := cat.Database("test_database"); found != db {
		t.Error(found)
	}
	dbs := cat.Databases()
	if len(dbs) != 2 {
		t.Error(dbs)
	}
	if dbs[1] != db {
		t.Error(dbs)
	}
}

func TestCreateTable(t *testing.T) {
	db := cat.CreateDatabase("test_create_table")
	table := cat.CreateTable(db, "test_create_table", []tuple.Name{tuple.Name{Name: "column"}}, []tuple.Type{tuple.Type{Kind: tuple.INT64}}, []int{0}, []int{0}, []int{})
	if found := cat.Table(db, "test_create_table"); found != table {
		t.Error(found)
	}
	schema := cat.Schema(table)
	if len(schema.Names) != 1 || schema.Names[0].Name != "column" {
		panic(schema.Names)
	}
	if len(schema.Schema) != 1 || schema.Schema[0].Kind != tuple.INT64 {
		panic(schema)
	}
	tables := cat.Tables(db)
	if len(tables) != 1 || tables[0] != table {
		t.Error(tables)
	}
}

func TestCreateIndex(t *testing.T) {
	names := []tuple.Name{tuple.Name{Name: "id"}, tuple.Name{Name: "bar_id"}}
	types := []tuple.Type{tuple.Type{Kind: tuple.INT64}, tuple.Type{Kind: tuple.INT64}}
	table := cat.CreateTable(RootDatabase, "test_create_index", names, types, []int{0}, []int{0}, []int{})
	index := cat.CreateIndex(RootDatabase, "test_create_index_bar", table, []int{1})
	getTable, getColumns := cat.Index(index)
	if getTable != table {
		t.Error(getTable)
	}
	if !reflect.DeepEqual(getColumns, []int{1}) {
		t.Error(getColumns)
	}
	indexes := cat.Indexes(table)
	if len(indexes) != 1 {
		t.Error(indexes)
	}
	if !reflect.DeepEqual(indexes[index], []int{1}) {
		t.Error(indexes[index])
	}
	indexes = cat.Indexes(table + 1)
	if len(indexes) != 0 {
		t.Error(indexes)
	}
}

func TestStats(t *testing.T) {
	table := cat.CreateTable(RootDatabase, "test_stats", []tuple.Name{tuple.Name{Name: "column"}}, []tuple.Type{tuple.Type{Kind: tuple.INT64}}, []int{0}, []int{0}, []int{})
	cat.PutTableCardinality(table, 10)
	if cat.Cardinality(table) != 10 {
		t.Error()
	}
	cat.PutColumnUniqueCardinality(table, 0, 100)
	if cat.ColumnUniqueCardinality(table, 0) != 100 {
		t.Error()
	}
}

func TestSimpleCatalog(t *testing.T) {
	db := cat.CreateDatabase("test_simple_database")
	table := cat.CreateTable(db, "test_nested_table", []tuple.Name{tuple.Name{Name: "column"}}, []tuple.Type{tuple.Type{Kind: tuple.INT64}}, []int{0}, []int{0}, []int{})
	for _, simple := range cat.SimpleCatalog().Catalog {
		if *simple.Name == "test_simple_database" {
			if len(simple.Table) != 1 || *simple.Table[0].Name != "test_nested_table" || *simple.Table[0].SerializationId != table {
				t.Error(simple.Table)
			}
			return
		}
	}
	t.Error(cat.SimpleCatalog())
}

func TestKeyColumns(t *testing.T) {
	schema := Schema{PrimaryKey: []int{1, 2, 3}, ClusterBy: []int{4, 2}}
	key := schema.KeyColumns()
	if !reflect.DeepEqual(key, []int{4, 2, 1, 3}) {
		t.Error(key)
	}
}
