package meta

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type Catalog struct {
	store store.Interface
}

const (
	RootDatabase  int64 = 0
	NotFound            = -1
	AlreadyExists       = -2
)

// Sequences
const (
	seqNames = 0
)

// Schemas
var (
	schemaInt = tuple.Schema{
		tuple.Column{Type: tuple.INT64},
	}
	schemaString = tuple.Schema{
		tuple.Column{Type: tuple.STRING},
	}
	schemaIndexed = tuple.Schema{
		tuple.Column{Type: tuple.INT64},                                          // table
		tuple.Column{Type: tuple.ARRAY, Array: &tuple.Column{Type: tuple.INT64}}, // columns
	}
)

type jsonSchema struct {
	Columns                            tuple.Names
	Schema                             tuple.Schema
	PrimaryKey, PartitionBy, ClusterBy []int
}

func (cat Catalog) CreateDatabase(name ...string) int64 {
	parent := RootDatabase
	for _, child := range name {
		key := []byte(fmt.Sprintf("system.database.%d.%s", parent, child))
		value, err := cat.store.Get(key)
		if err == pebble.ErrNotFound {
			parent = cat.next(seqNames, 1)
			cat.store.Set(key, schemaInt.Marshal(parent))
		} else {
			schemaInt.Unmarshal(value, &parent)
		}
	}
	return parent
}

func (cat Catalog) CreateTable(database int64, name string, columns tuple.Names, schema tuple.Schema, primaryKey, partitionBy, clusterBy []int) int64 {
	// Check if key exists.
	key := []byte(fmt.Sprintf("system.table.%d.%s", database, name))
	_, err := cat.store.Get(key)
	if err != pebble.ErrNotFound {
		return AlreadyExists
	}
	// Create an ID for the table.
	table := cat.next(seqNames, 0)
	value := schemaInt.Marshal(table)
	cat.store.Set(key, value)
	// Serialize the schema into JSON.
	jsonValue, err := json.Marshal(jsonSchema{columns, schema, primaryKey, partitionBy, clusterBy})
	if err != nil {
		panic(err)
	}
	// Store the schema of the table.
	key = []byte(fmt.Sprintf("system.schema.%d", table))
	value = schemaString.Marshal(string(jsonValue))
	cat.store.Set(key, value)
	return table
}

func (cat Catalog) CreateIndex(database int64, name string, table int64, columns []int) int64 {
	// Check if key exists.
	key := []byte(fmt.Sprintf("system.index.%d.%s", database, name))
	_, err := cat.store.Get(key)
	if err != pebble.ErrNotFound {
		return AlreadyExists
	}
	// Create an ID for the index.
	index := cat.next(seqNames, 0)
	value := schemaInt.Marshal(index)
	cat.store.Set(key, value)
	// Store the list of indexed columns.
	key = []byte(fmt.Sprintf("system.indexed.%d", index))
	columnsI := make([]interface{}, len(columns))
	for i, c := range columns {
		columnsI[i] = int64(c)
	}
	value = schemaIndexed.Marshal(table, columnsI)
	cat.store.Set(key, value)
	return index
}

func (cat Catalog) PutTableCardinality(table int64, cardinality int64) {
	key := []byte(fmt.Sprintf("system.cardinality.%d", table))
	value := schemaInt.Marshal(cardinality)
	err := cat.store.Set(key, value)
	if err != nil {
		panic(err)
	}
}

func (cat Catalog) PutColumnUniqueCardinality(table int64, column int, cardinality int64) {
	key := []byte(fmt.Sprintf("system.cucardinality.%d.%d", table, column))
	value := schemaInt.Marshal(cardinality)
	err := cat.store.Set(key, value)
	if err != nil {
		panic(err)
	}
}

func (cat Catalog) Database(name ...string) int64 {
	parent := RootDatabase
	for _, child := range name {
		key := []byte(fmt.Sprintf("system.database.%d.%s", parent, child))
		value, err := cat.store.Get(key)
		if err == pebble.ErrNotFound {
			return NotFound
		} else {
			schemaInt.Unmarshal(value, &parent)
		}
	}
	return parent
}

func (cat Catalog) Databases() []int64 {
	dbs := []int64{RootDatabase}
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: []byte("system.database."),
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, "system.database.") {
			break
		}
		var db int64
		schemaInt.Unmarshal(iter.Value(), &db)
		dbs = append(dbs, db)
	}
	return dbs
}

func (cat Catalog) Table(database int64, name string) int64 {
	key := []byte(fmt.Sprintf("system.table.%d.%s", database, name))
	value, err := cat.store.Get(key)
	if err == pebble.ErrNotFound {
		return NotFound
	}
	if err != nil {
		panic(err)
	}
	var table int64
	schemaInt.Unmarshal(value, &table)
	return table
}

func (cat Catalog) Schema(table int64) (columns tuple.Names, schema tuple.Schema, primaryKey, partitionBy, clusterBy []int) {
	key := []byte(fmt.Sprintf("system.schema.%d", table))
	value, err := cat.store.Get(key)
	if err != nil {
		panic(err)
	}
	var jsonString string
	schemaString.Unmarshal(value, &jsonString)
	var jsonValue jsonSchema
	json.Unmarshal([]byte(jsonString), &jsonValue)
	return jsonValue.Columns, jsonValue.Schema, jsonValue.PrimaryKey, jsonValue.PartitionBy, jsonValue.ClusterBy
}

func (cat Catalog) Tables(database int64) []int64 {
	prefix := fmt.Sprintf("system.table.%d.", database)
	tables := make([]int64, 0)
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: []byte(prefix),
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, prefix) {
			break
		}
		var table int64
		schemaInt.Unmarshal(iter.Value(), &table)
		tables = append(tables, table)
	}
	return tables
}

func (cat Catalog) Index(index int64) (table int64, columns []int) {
	key := []byte(fmt.Sprintf("system.indexed.%d", index))
	value, err := cat.store.Get(key)
	if err != nil {
		panic(err)
	}
	var columnsI []interface{}
	schemaIndexed.Unmarshal(value, &table, &columnsI)
	columns = make([]int, len(columnsI))
	for i, c := range columnsI {
		columns[i] = int(c.(int64))
	}
	return
}

func (cat Catalog) Indexes(table int64) map[int64][]int {
	indexes := make(map[int64][]int)
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: []byte("system.indexed."),
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, "system.indexed.") {
			break
		}
		index, _ := strconv.ParseInt(key[len("system.indexed."):], 10, 64)
		var foundTable int64
		var foundColumns []interface{}
		schemaIndexed.Unmarshal(iter.Value(), &foundTable, &foundColumns)
		if foundTable == table {
			columns := make([]int, len(foundColumns))
			for i, c := range foundColumns {
				columns[i] = int(c.(int64))
			}
			indexes[index] = columns
		}
	}
	return indexes
}

func (cat Catalog) Cardinality(table int64) int64 {
	key := []byte(fmt.Sprintf("system.cardinality.%d", table))
	value, err := cat.store.Get(key)
	if err == pebble.ErrNotFound {
		return NotFound
	}
	if err != nil {
		panic(err)
	}
	var card int64
	schemaInt.Unmarshal(value, &card)
	return card
}

func (cat Catalog) ColumnUniqueCardinality(table int64, column int) int64 {
	key := []byte(fmt.Sprintf("system.cucardinality.%d.%d", table, column))
	value, err := cat.store.Get(key)
	if err == pebble.ErrNotFound {
		return NotFound
	}
	if err != nil {
		panic(err)
	}
	var card int64
	schemaInt.Unmarshal(value, &card)
	return card
}

func (cat Catalog) SimpleCatalog() *zetasql.SimpleCatalogProto {
	root := zclient.EmptyCatalog()
	root.Table = cat.simpleTables(RootDatabase)
	root.Catalog = cat.simpleCatalogs(RootDatabase)
	return root
}

func (cat Catalog) simpleTables(database int64) (tables []*zetasql.SimpleTableProto) {
	prefix := fmt.Sprintf("system.table.%d.", database)
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: []byte(prefix),
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, prefix) {
			break
		}
		var table int64
		schemaInt.Unmarshal(iter.Value(), &table)
		name := key[len(prefix):]
		tables = append(tables, cat.simpleTable(table, name))
	}
	return
}

func (cat Catalog) simpleTable(table int64, name string) *zetasql.SimpleTableProto {
	columns, schema, primaryKey, _, _ := cat.Schema(table)
	return &zetasql.SimpleTableProto{
		Name:                  &name,
		SerializationId:       &table,
		Column:                simpleColumns(columns, schema),
		PrimaryKeyColumnIndex: simplePrimaryKey(primaryKey),
	}
}

func simpleColumns(columns tuple.Names, schema tuple.Schema) []*zetasql.SimpleColumnProto {
	cs := make([]*zetasql.SimpleColumnProto, len(columns))
	for i := range columns {
		cs[i] = simpleColumn(columns[i].Name, schema[i].ZetaType(columns[i]))
	}
	return cs
}

func simpleColumn(name string, column *zetasql.TypeProto) *zetasql.SimpleColumnProto {
	return &zetasql.SimpleColumnProto{
		Name: &name,
		Type: column,
	}
}

func simplePrimaryKey(primaryKey []int) []int32 {
	copy := make([]int32, len(primaryKey))
	for i, c := range primaryKey {
		copy[i] = int32(c)
	}
	return copy
}

func (cat Catalog) simpleCatalogs(parent int64) (dbs []*zetasql.SimpleCatalogProto) {
	prefix := fmt.Sprintf("system.database.%d.", parent)
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: []byte(prefix),
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, prefix) {
			break
		}
		var database int64
		schemaInt.Unmarshal(iter.Value(), &database)
		name := key[len(prefix):]
		dbs = append(dbs, cat.simpleCatalog(database, name))
	}
	return
}

func (cat Catalog) simpleCatalog(database int64, name string) *zetasql.SimpleCatalogProto {
	root := zclient.EmptyCatalog()
	root.Name = &name
	root.Table = cat.simpleTables(database)
	root.Catalog = cat.simpleCatalogs(database)
	return root
}

func New(store store.Interface) Catalog {
	return Catalog{store}
}

func KeyColumns(primaryKey, clusterBy []int) []int {
	clusterByContains := func(c int) bool {
		for _, x := range clusterBy {
			if c == x {
				return true
			}
		}
		return false
	}
	var key []int
	key = append(key, clusterBy...)
	for _, c := range primaryKey {
		if !clusterByContains(c) {
			key = append(key, c)
		}
	}
	return key
}

func (cat Catalog) next(seq, start int64) int64 {
	key := []byte(fmt.Sprintf("system.sequence.%d", seq))
	value, err := cat.store.Get(key)
	if err == pebble.ErrNotFound {
		cat.store.Set(key, schemaInt.Marshal(int64(start)))
		return start
	}
	var next int64
	schemaInt.Unmarshal(value, &next)
	next++
	cat.store.Set(key, schemaInt.Marshal(next))
	return next
}
