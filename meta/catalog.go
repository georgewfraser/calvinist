package meta

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"strconv"
	"strings"

	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type Catalog struct {
	store store.Interface
}

func (cat Catalog) CreateDatabase(name ...string) {
	value := cat.countPrefix("system.databases.")
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	cat.store.Put([]byte(key), i32b(value))
}

func (cat Catalog) CreateTable(name []string, columns []Column, primaryKey, partitionBy, clusterBy []int) {
	id := cat.createTableName(name)
	cat.createLayout(id, columns, primaryKey, partitionBy, clusterBy)
}

func (cat Catalog) PutTableCardinality(table int, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d", table)
	cat.store.Put([]byte(key), i64b(cardinality))
}

func (cat Catalog) PutColumnUniqueCardinality(table, column int, cardinality int64) {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	cat.store.Put([]byte(key), i64b(cardinality))
}

func (cat Catalog) createTableName(name []string) int {
	value := cat.countPrefix("system.tables.")
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	cat.store.Put([]byte(key), i32b(value))
	return value
}

func (cat Catalog) createLayout(id int, columns []Column, primaryKey, partitionBy, clusterBy []int) {
	var value bytes.Buffer
	gob.NewEncoder(&value).Encode(layout{columns, primaryKey, partitionBy, clusterBy})
	key := fmt.Sprintf("system.layouts.%d", id)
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

func (cat Catalog) Database(name ...string) int {
	key := fmt.Sprintf("system.databases.%s", strings.Join(name, "."))
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic("no database " + strings.Join(name, "."))
	}
	return b32i(cat.store.Get([]byte(key)))
}

func (cat Catalog) Table(name ...string) int {
	key := fmt.Sprintf("system.tables.%s", strings.Join(name, "."))
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic("no table " + strings.Join(name, "."))
	}
	return b32i(cat.store.Get([]byte(key)))
}

func (cat Catalog) Columns(table int) []Column {
	key := fmt.Sprintf("system.layouts.%d", table)
	value := cat.store.Get([]byte(key))
	if value == nil {
		panic("no table " + strconv.Itoa(table))
	}
	var layout layout
	err := gob.NewDecoder(bytes.NewReader(value)).Decode(&layout)
	if err != nil {
		panic(err)
	}
	return layout.Columns
}

func (cat Catalog) Column(table int, name string) int {
	for i, c := range cat.Columns(table) {
		if c.Name == name {
			return i
		}
	}
	panic("no column " + name)
}

func (cat Catalog) Index(table int, name string) int {
	panic("TODO")
}

func (cat Catalog) TableFromRef(name *zetasql.TableRefProto) int {
	return cat.Table(strings.Split(*name.FullName, ".")...)
}

func (cat Catalog) ColumnFromRef(name *zetasql.ResolvedColumnProto) (table, column int) {
	table = cat.Table(strings.Split(*name.TableName, ".")...)
	column = cat.Column(table, *name.Name)
	return
}

func (cat Catalog) IndexFromRef(name *zetasql.ResolvedColumnProto) int {
	panic("TODO")
}

func (cat Catalog) Cardinality(table int) int64 {
	key := fmt.Sprintf("system.stats.%d", table)
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) ColumnUniqueCardinality(table, column int) int64 {
	key := fmt.Sprintf("system.stats.%d.%d", table, column)
	return b64i(cat.store.Get([]byte(key)))
}

func (cat Catalog) SimpleCatalog() *zetasql.SimpleCatalogProto {
	var tables []*zetasql.SimpleTableProto
	for key, value := cat.store.Next([]byte("system.tables.")); key != nil; key, value = cat.store.Next(key) {
		var table zetasql.SimpleTableProto
		name := string(key)[len("system.tables."):]
		if strings.Contains(name, ".") {
			panic("TODO deal with nested names")
		}
		table.Name = point(name)
		for _, column := range cat.Columns(b32i(value)) {
			table.Column = append(table.Column, &zetasql.SimpleColumnProto{
				Name: point(column.Name),
				Type: column.Type.ZetaType(),
			})
		}
		tables = append(tables, &table)

	}
	return &zetasql.SimpleCatalogProto{
		Table: tables,
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			LanguageOptions:    zclient.DefaultAnalyzerOptions().LanguageOptions,
			IncludeFunctionIds: zclient.AllFns(),
		},
	}
}

func point(s string) *string {
	return &s
}

func New(store store.Interface) Catalog {
	return Catalog{store}
}

type Column struct {
	Name    string
	Type    Type
	NotNull bool
}

func (c Column) String() string {
	var s strings.Builder
	s.WriteString(c.Name)
	s.WriteRune(' ')
	s.WriteString(c.Type.String())
	if c.NotNull {
		s.WriteString(" NotNull")
	}
	return s.String()
}

type layout struct {
	Columns                            []Column
	PrimaryKey, PartitionBy, ClusterBy []int
}

func i32b(id int) []byte {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(id))
	return buf[:]
}

func b32i(bs []byte) int {
	return int(binary.LittleEndian.Uint32(bs))
}

func i64b(id int64) []byte {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(id))
	return buf[:]
}

func b64i(bs []byte) int64 {
	return int64(binary.LittleEndian.Uint64(bs))
}
