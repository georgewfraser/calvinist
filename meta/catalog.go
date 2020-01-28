package meta

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"strings"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type Catalog struct {
	store store.Interface
}

type layout struct {
	Columns                            []Column
	PrimaryKey, PartitionBy, ClusterBy []int
}

func (cat Catalog) CreateDatabase(name ...string) {
	if len(name) == 0 {
		return
	}
	value := int64(cat.countPrefix([]byte("system.databases.")))
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	cat.store.Set([]byte(key), i64b(value))
}

func (cat Catalog) CreateTable(name []string, columns []Column, primaryKey, partitionBy, clusterBy []int) int64 {
	id := cat.createTableName(name)
	cat.createLayout(id, columns, primaryKey, partitionBy, clusterBy)
	return id
}

func (cat Catalog) PutTableCardinality(table int64, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d", table)
	cat.store.Set([]byte(key), i64b(cardinality))
}

func (cat Catalog) PutColumnUniqueCardinality(table int64, column int, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	cat.store.Set([]byte(key), i64b(cardinality))
}

func (cat Catalog) createTableName(name []string) int64 {
	value := int64(cat.countPrefix([]byte("system.tables.")))
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	cat.store.Set([]byte(key), i64b(value))
	return value
}

func (cat Catalog) createLayout(table int64, columns []Column, primaryKey, partitionBy, clusterBy []int) {
	var value bytes.Buffer
	gob.NewEncoder(&value).Encode(layout{columns, primaryKey, partitionBy, clusterBy})
	key := fmt.Sprintf("system.layouts.%d", table)
	cat.store.Set([]byte(key), value.Bytes())
}

func (cat Catalog) countPrefix(prefix []byte) int {
	count := 0
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: prefix,
	})
	defer iter.Close()
	for iter.First(); iter.Valid() && bytes.HasPrefix(iter.Key(), prefix); iter.Next() {
		count++
	}
	return count
}

func (cat Catalog) Database(name ...string) int64 {
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	return b64i(value)
}

func (cat Catalog) Table(name ...string) int64 {
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	return b64i(value)
}

func (cat Catalog) layout(table int64) layout {
	key := fmt.Sprintf("system.layouts.%d", table)
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	var layout layout
	err = gob.NewDecoder(bytes.NewReader(value)).Decode(&layout)
	if err != nil {
		panic(err)
	}
	return layout
}

func (cat Catalog) Tables() []int64 {
	prefix := []byte("system.tables.")
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: prefix,
	})
	defer iter.Close()
	var tables []int64
	for iter.First(); iter.Valid() && bytes.HasPrefix(iter.Key(), prefix); iter.Next() {
		tables = append(tables, int64(binary.LittleEndian.Uint64(iter.Value())))
	}
	return tables
}

func (cat Catalog) Columns(table int64) []Column {
	return cat.layout(table).Columns
}

func (cat Catalog) Column(table int64, name string) int {
	for i, c := range cat.Columns(table) {
		if c.Name == name {
			return i
		}
	}
	panic("no column " + name)
}

// Key is the conjunction (clusterByColumns, otherPrimaryKeyColumns).
// This guarantees a unique key for every row, and it clusters related items together according to the user-specified clusterByKey.
func (cat Catalog) Key(table int64) []Column {
	var keyColumns []Column
	layout := cat.layout(table)
	alreadyUsed := make([]bool, len(layout.Columns))
	for _, clusterByColumn := range layout.ClusterBy {
		keyColumns = append(keyColumns, layout.Columns[clusterByColumn])
		alreadyUsed[clusterByColumn] = true
	}
	for _, primaryKeyColumn := range layout.PrimaryKey {
		if !alreadyUsed[primaryKeyColumn] {
			keyColumns = append(keyColumns, layout.Columns[primaryKeyColumn])
		}
	}
	return keyColumns
}

func (cat Catalog) CreateIndex(table int64, column int) int64 {
	key := fmt.Sprintf("system.index.%d.%d", table, column)
	value := int64(cat.countPrefix([]byte("system.index.")))
	cat.store.Set([]byte(key), i64b(value))
	return value
}

func (cat Catalog) IsIndex(table int64, column int) bool {
	key := fmt.Sprintf("system.index.%d.%d", table, column)
	value, _ := cat.store.Get([]byte(key))
	return value != nil
}

func (cat Catalog) Index(table int64, column int) int64 {
	key := fmt.Sprintf("system.index.%d.%d", table, column)
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	return int64(binary.LittleEndian.Uint64(value))
}

func (cat Catalog) IsClusteredIndex(table int64, column int) bool {
	layout := cat.layout(table)
	if len(layout.ClusterBy) > 0 {
		return column == layout.ClusterBy[0]
	}
	return column == layout.PrimaryKey[0]
}

func (cat Catalog) Cardinality(table int64) int64 {
	key := fmt.Sprintf("system.stats.%d", table)
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	return b64i(value)
}

func (cat Catalog) ColumnUniqueCardinality(table int64, column int) int64 {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	value, err := cat.store.Get([]byte(key))
	if err != nil {
		panic(err)
	}
	return b64i(value)
}

func (cat Catalog) SimpleCatalog() *zetasql.SimpleCatalogProto {
	root := zclient.EmptyCatalog()
	prefix := []byte("system.tables.")
	iter := cat.store.NewIter(&pebble.IterOptions{
		LowerBound: prefix,
	})
	defer iter.Close()
	for iter.First(); iter.Valid() && bytes.HasPrefix(iter.Key(), prefix); iter.Next() {
		name := string(iter.Key())
		name = name[len("system.tables."):]
		path := strings.Split(name, ".")
		id := b64i(iter.Value())
		var columns []*zetasql.SimpleColumnProto
		for _, column := range cat.Columns(id) {
			name := column.Name
			columns = append(columns, &zetasql.SimpleColumnProto{
				Name: &name,
				Type: column.Type.ZetaType(),
			})
		}
		addTable(root, path, &zetasql.SimpleTableProto{
			Name:            &path[len(path)-1],
			SerializationId: &id,
			Column:          columns,
		})
	}
	return root
}

func addTable(root *zetasql.SimpleCatalogProto, name []string, table *zetasql.SimpleTableProto) {
	// If there is no parent path, add the table to root.
	if len(name) == 1 {
		root.Table = append(root.Table, table)
		return
	}
	// If the parent path refers to a catalog that already exists, add the table to that catalog.
	for _, cat := range root.Catalog {
		if *cat.Name == name[0] {
			addTable(cat, name[1:], table)
			return
		}
	}
	// Otherwise, create a new catalog and add the table to it.
	cat := zclient.EmptyCatalog()
	cat.Name = &name[0]
	root.Catalog = append(root.Catalog, cat)
	addTable(cat, name[1:], table)
}

func i64b(id int64) []byte {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(id))
	return buf[:]
}

func b64i(bs []byte) int64 {
	return int64(binary.LittleEndian.Uint64(bs))
}

func New(store store.Interface) Catalog {
	return Catalog{store}
}
