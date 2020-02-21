package meta

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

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
type encoder []tuple.Type

var (
	schemaInt = encoder{
		tuple.Type{Kind: tuple.INT64},
	}
	schemaString = encoder{
		tuple.Type{Kind: tuple.STRING},
	}
	schemaIndexed = encoder{
		tuple.Type{Kind: tuple.INT64},                                        // table
		tuple.Type{Kind: tuple.ARRAY, Array: &tuple.Type{Kind: tuple.INT64}}, // columns
	}
)

type jsonSchema struct {
	Columns                            []tuple.Name
	Schema                             []tuple.Type
	PrimaryKey, PartitionBy, ClusterBy []int
}

func (schema encoder) marshal(values ...interface{}) []byte {
	if len(schema) != len(values) {
		panic("length mismatch")
	}
	var out bytes.Buffer
	for i := range schema {
		schema[i].Marshal(values[i], &out)
	}
	return out.Bytes()
}

func (schema encoder) unmarshal(marshal []byte, values ...interface{}) {
	if len(schema) != len(values) {
		panic("length mismatch")
	}
	in := bytes.NewReader(marshal)
	for i := range schema {
		value := schema[i].Unmarshal(in)
		// Set reference
		switch schema[i].Kind {
		case tuple.INT64:
			*values[i].(*int64) = value.(int64)
		case tuple.BOOL:
			*values[i].(*bool) = value.(bool)
		case tuple.DOUBLE:
			*values[i].(*float64) = value.(float64)
		case tuple.ENUM:
			*values[i].(*int32) = value.(int32)
		case tuple.NUMERIC:
			values[i].(*big.Int).Set(value.(*big.Int))
		case tuple.DATE, tuple.TIMESTAMP:
			*values[i].(*time.Time) = value.(time.Time)
		case tuple.STRING:
			*values[i].(*string) = value.(string)
		case tuple.BYTES:
			*values[i].(*[]byte) = value.([]byte)
		case tuple.STRUCT, tuple.ARRAY:
			*values[i].(*[]interface{}) = value.([]interface{})
		default:
			panic(schema[i].Kind)
		}
	}
}

func (cat Catalog) CreateDatabase(name ...string) int64 {
	parent := RootDatabase
	for _, child := range name {
		key := []byte(fmt.Sprintf("system.database.%d.%s", parent, child))
		value, err := cat.store.Get(key)
		if err == pebble.ErrNotFound {
			parent = cat.next(seqNames, 1)
			cat.store.Set(key, schemaInt.marshal(parent))
		} else {
			schemaInt.unmarshal(value, &parent)
		}
	}
	return parent
}

func (cat Catalog) CreateTable(database int64, name string, columns []tuple.Name, schema []tuple.Type, primaryKey, partitionBy, clusterBy []int) int64 {
	// Check if key exists.
	key := []byte(fmt.Sprintf("system.table.%d.%s", database, name))
	_, err := cat.store.Get(key)
	if err != pebble.ErrNotFound {
		return AlreadyExists
	}
	// Create an ID for the table.
	table := cat.next(seqNames, 0)
	value := schemaInt.marshal(table)
	cat.store.Set(key, value)
	// Serialize the schema into JSON.
	jsonValue, err := json.Marshal(jsonSchema{columns, schema, primaryKey, partitionBy, clusterBy})
	if err != nil {
		panic(err)
	}
	// Store the schema of the table.
	key = []byte(fmt.Sprintf("system.schema.%d", table))
	value = schemaString.marshal(string(jsonValue))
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
	value := schemaInt.marshal(index)
	cat.store.Set(key, value)
	// Store the list of indexed columns.
	key = []byte(fmt.Sprintf("system.indexed.%d", index))
	columnsI := make([]interface{}, len(columns))
	for i, c := range columns {
		columnsI[i] = int64(c)
	}
	value = schemaIndexed.marshal(table, columnsI)
	cat.store.Set(key, value)
	return index
}

func (cat Catalog) PutTableCardinality(table int64, cardinality int64) {
	key := []byte(fmt.Sprintf("system.cardinality.%d", table))
	value := schemaInt.marshal(cardinality)
	err := cat.store.Set(key, value)
	if err != nil {
		panic(err)
	}
}

func (cat Catalog) PutColumnUniqueCardinality(table int64, column int, cardinality int64) {
	key := []byte(fmt.Sprintf("system.cucardinality.%d.%d", table, column))
	value := schemaInt.marshal(cardinality)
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
			schemaInt.unmarshal(value, &parent)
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
		schemaInt.unmarshal(iter.Value(), &db)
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
	schemaInt.unmarshal(value, &table)
	return table
}

type Schema struct {
	Names                              []tuple.Name
	Types                              []tuple.Type
	PrimaryKey, PartitionBy, ClusterBy []int
}

func (cat Catalog) Schema(table int64) Schema {
	key := []byte(fmt.Sprintf("system.schema.%d", table))
	value, err := cat.store.Get(key)
	if err != nil {
		panic(err)
	}
	var jsonString string
	schemaString.unmarshal(value, &jsonString)
	var jsonValue jsonSchema
	json.Unmarshal([]byte(jsonString), &jsonValue)
	return Schema{jsonValue.Columns, jsonValue.Schema, jsonValue.PrimaryKey, jsonValue.PartitionBy, jsonValue.ClusterBy}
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
		schemaInt.unmarshal(iter.Value(), &table)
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
	schemaIndexed.unmarshal(value, &table, &columnsI)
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
		schemaIndexed.unmarshal(iter.Value(), &foundTable, &foundColumns)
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
	schemaInt.unmarshal(value, &card)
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
	schemaInt.unmarshal(value, &card)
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
		schemaInt.unmarshal(iter.Value(), &table)
		name := key[len(prefix):]
		tables = append(tables, cat.simpleTable(table, name))
	}
	return
}

func (cat Catalog) simpleTable(table int64, name string) *zetasql.SimpleTableProto {
	schema := cat.Schema(table)
	return &zetasql.SimpleTableProto{
		Name:                  &name,
		SerializationId:       &table,
		Column:                simpleColumns(schema.Names, schema.Types),
		PrimaryKeyColumnIndex: simplePrimaryKey(schema.PrimaryKey),
	}
}

func simpleColumns(columns []tuple.Name, schema []tuple.Type) []*zetasql.SimpleColumnProto {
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
		schemaInt.unmarshal(iter.Value(), &database)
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

func (schema Schema) KeyColumns() []int {
	var key []int
	key = append(key, schema.ClusterBy...)
	for _, c := range schema.PrimaryKey {
		if !contains(schema.ClusterBy, c) {
			key = append(key, c)
		}
	}
	return key
}

func (schema Schema) IndexColumns(index []int) []int {
	var all []int
	all = append(all, index...)
	for _, c := range schema.ClusterBy {
		if !contains(index, c) {
			all = append(all, c)
		}
	}
	for _, c := range schema.PrimaryKey {
		if !contains(index, c) && !contains(schema.ClusterBy, c) {
			all = append(all, c)
		}
	}
	return all
}

func contains(columns []int, c int) bool {
	for _, x := range columns {
		if c == x {
			return true
		}
	}
	return false
}

func (cat Catalog) next(seq, start int64) int64 {
	key := []byte(fmt.Sprintf("system.sequence.%d", seq))
	value, err := cat.store.Get(key)
	if err == pebble.ErrNotFound {
		cat.store.Set(key, schemaInt.marshal(int64(start)))
		return start
	}
	var next int64
	schemaInt.unmarshal(value, &next)
	next++
	cat.store.Set(key, schemaInt.marshal(next))
	return next
}
