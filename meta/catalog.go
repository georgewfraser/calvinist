package meta

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"strings"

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
	value := int64(cat.countPrefix("system.databases."))
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	cat.store.Put([]byte(key), i64b(value))
}

func (cat Catalog) CreateTable(name []string, columns []Column, primaryKey, partitionBy, clusterBy []int) int64 {
	id := cat.createTableName(name)
	cat.createLayout(id, columns, primaryKey, partitionBy, clusterBy)
	return id
}

func (cat Catalog) PutTableCardinality(table int64, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d", table)
	cat.store.Put([]byte(key), i64b(cardinality))
}

func (cat Catalog) PutColumnUniqueCardinality(table int64, column int, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	cat.store.Put([]byte(key), i64b(cardinality))
}

func (cat Catalog) createTableName(name []string) int64 {
	value := int64(cat.countPrefix("system.tables."))
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	cat.store.Put([]byte(key), i64b(value))
	return value
}

func (cat Catalog) createLayout(table int64, columns []Column, primaryKey, partitionBy, clusterBy []int) {
	var value bytes.Buffer
	gob.NewEncoder(&value).Encode(layout{columns, primaryKey, partitionBy, clusterBy})
	key := fmt.Sprintf("system.layouts.%d", table)
	cat.store.Put([]byte(key), value.Bytes())
}

func (cat Catalog) countPrefix(prefix string) int {
	count := 0
	key, _ := cat.store.Next([]byte(prefix))
	for key != nil && bytes.HasPrefix(key, []byte(prefix)) {
		count++
		key, _ = cat.store.Next(key)
	}
	return count
}

func (cat Catalog) Database(name ...string) int64 {
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic("no database " + strings.Join(name, "."))
	}
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) Table(name ...string) int64 {
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic("no table " + strings.Join(name, "."))
	}
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) layout(table int64) layout {
	key := fmt.Sprintf("system.layouts.%d", table)
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic(table)
	}
	var layout layout
	err := gob.NewDecoder(bytes.NewReader(value)).Decode(&layout)
	if err != nil {
		panic(err)
	}
	return layout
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

func (cat Catalog) Index(table int64, name string) int {
	panic("TODO")
}

func (cat Catalog) ColumnFromRef(name *zetasql.ResolvedColumnProto) (table int64, column int) {
	table = cat.Table(strings.Split(*name.TableName, ".")...)
	column = cat.Column(table, *name.Name)
	return
}

func (cat Catalog) IndexFromRef(name *zetasql.ResolvedColumnProto) int64 {
	panic("TODO")
}

func (cat Catalog) Cardinality(table int64) int64 {
	key := fmt.Sprintf("system.stats.%d", table)
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) ColumnUniqueCardinality(table int64, column int) int64 {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) SimpleCatalog() *zetasql.SimpleCatalogProto {
	root := zclient.EmptyCatalog()
	for key, value := cat.store.Next([]byte("system.tables.")); key != nil; key, value = cat.store.Next(key) {
		name := string(key)
		name = name[len("system.tables."):]
		path := strings.Split(name, ".")
		id := b64i(value)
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
