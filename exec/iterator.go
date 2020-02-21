package exec

import (
	"bytes"
	"encoding/binary"
	"io"
	"math/rand"
	"time"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

type Callback func(Frame)

type Iterator interface {
	Execute(Frame, store.Interface, Callback)
}

type Frame interface {
	Now() time.Time
	Rand() *rand.Rand
	Get(Slot) interface{}
	Set(Slot, interface{})
	IsNull(Slot) bool
	SetNull(Slot)
	Type(Slot) tuple.Type
	String() string
}

type (
	Output struct{}

	TableFreeScan struct {
		Parent Iterator
	}

	SeqScan struct {
		Parent Iterator
		Table  int64
		// Value[i] == -1 indicates column i in the tuple is not read
		Key, Value []Slot
	}

	ClusteredIndexScan struct {
		Parent Iterator
		Equals []Node
		Table  int64
		// Value[i] == -1 indicates column i in the tuple is not read
		Key, Value []Slot
	}

	IndexScan struct {
		Parent Iterator
		Index  int64
		Equals []Node
		Table  int64
		// Position in the index of each column of the table key.
		IndexKey, TableKey []int
		// Value[i] == -1 indicates column i in the tuple is not read.
		Key, Value []Slot
	}

	Filter struct {
		Parent    Iterator
		Predicate Node
	}

	Project struct {
		Parent  Iterator
		Compute []Node
		Slots   []Slot
	}

	NestedLoop struct {
		Left, Right Iterator
		JoinType    opt.JoinType
		Predicate   Node
		Mark        Slot
	}

	IndexLoop struct {
		Left, Right Iterator
		JoinType    opt.JoinType
		Predicate   Node
		Mark        Slot
	}

	HashJoin struct {
		Left, Right         Iterator
		HashLeft, HashRight []Node
		JoinType            opt.JoinType
		Predicate           Node
		Mark                Slot
	}

	Aggregate struct {
		Parent                Iterator
		GroupBy, Aggregate    []Slot
		AggregateFns          []opt.Function
		Distinct, IgnoreNulls []bool
		Slots                 []Slot
	}

	Limit struct {
		Parent        Iterator
		Limit, Offset int
	}

	Sort struct {
		Parent  Iterator
		OrderBy []Slot
		Desc    []bool
	}

	SetOperation struct {
		Left, Right Iterator
		Operation   opt.SetOp
		Distinct    bool
	}

	CreateTempTable struct {
		Parent Iterator
		Name   string
	}

	GetTempTable struct {
		Name string
	}

	Insert struct {
		Parent Iterator
		Table  int64
		// Value[i] == -1 indicates column i in the tuple is nil
		Key, Value []Slot
	}

	Values struct {
		Parent Iterator
		Rows   [][]Node
		Slots  []Slot
	}

	Update struct {
		Parent          Iterator
		Targets, Values []Slot
	}

	Delete struct {
		Parent Iterator
		Table  int64
	}

	ExecuteDML struct {
		opt.DML
	}

	CreateTableAs struct {
		Parent Iterator
		opt.CreateTable
	}
)

func (it Output) Execute(frame Frame, store store.Interface, then Callback) {
	then(frame)
}
func (it TableFreeScan) Execute(frame Frame, store store.Interface, then Callback) {
	it.Parent.Execute(frame, store, then)
}
func (it SeqScan) Execute(frame Frame, store store.Interface, then Callback) {
	from, until := make([]byte, 8), make([]byte, 8)
	binary.LittleEndian.PutUint64(from[:], uint64(it.Table))
	binary.LittleEndian.PutUint64(until[:], uint64(it.Table+1))
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: from,
		UpperBound: until,
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		unmarshal(iter.Key(), iter.Value(), it.Key, it.Value, frame)
		it.Parent.Execute(frame, store, then)
	}
}
func (it ClusteredIndexScan) Execute(frame Frame, store store.Interface, then Callback) {
	// The table is a map (tableId, clusterByColumns, otherPrimaryKeyColumns) -> value
	// Compute (clusterByColumns, otherPrimaryKeyColumns)
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, it.Table)
	for _, e := range it.Equals {
		e.Type(frame).Marshal(e.Execute(frame), &buf)
	}
	clusterByPrefix := buf.Bytes()
	// Iterate over the part of the tablespace with prefix (tableId, clusterByColumns, otherPrimaryKeyColumns), which is the index range we're interested in
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: clusterByPrefix,
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		if !bytes.HasPrefix(iter.Key(), clusterByPrefix) {
			return
		}
		// Execute the parent operator
		unmarshal(iter.Key(), iter.Value(), it.Key, it.Value, frame)
		it.Parent.Execute(frame, store, then)
	}
}
func (it IndexScan) Execute(frame Frame, store store.Interface, then Callback) {
	cat := meta.New(store)
	schema := cat.Schema(it.Table)
	// The index is a map (indexId, indexColumns, clusterByColumns, otherPrimaryKeyColumns) -> nil
	// The table is a map (tableId, clusterByColumns, otherPrimaryKeyColumns) -> value
	// Compute (indexId, indexColumn)
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, it.Index)
	for _, e := range it.Equals {
		e.Type(frame).Marshal(e.Execute(frame), &buf)
	}
	indexPrefix := buf.Bytes()
	// Iterate over the part of the tablespace with prefix (indexId, indexColumn), which is the index range we're interested in
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: indexPrefix,
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		if !bytes.HasPrefix(iter.Key(), indexPrefix) {
			return
		}
		// Extract (indexColumns, clusterByColumns, otherPrimaryKeyColumns) from the index key
		indexKey := bytes.NewReader(iter.Key())
		indexKey.Seek(8, io.SeekStart)
		row := make([][]byte, len(schema.Types))
		for _, column := range it.IndexKey {
			row[column] = schema.Types[column].UnmarshalBytes(indexKey)
		}
		// Compute (tableId, clusterByColumns, otherPrimaryKeyColumns)
		var tableKey bytes.Buffer
		binary.Write(&tableKey, binary.LittleEndian, it.Table)
		for _, column := range it.TableKey {
			binary.Write(&tableKey, binary.LittleEndian, row[column])
		}
		// Look up a row in the table
		tableValue, err := store.Get(tableKey.Bytes())
		if err != nil {
			panic(err)
		}
		// Execute the parent operator
		unmarshal(tableKey.Bytes(), tableValue, it.Key, it.Value, frame)
		it.Parent.Execute(frame, store, then)
	}
}
func (it Filter) Execute(frame Frame, store store.Interface, then Callback) {
	if it.Predicate.Execute(frame).(bool) {
		it.Parent.Execute(frame, store, then)
	}
}
func (it Project) Execute(frame Frame, store store.Interface, then Callback) {
	for i := range it.Compute {
		frame.Set(it.Slots[i], it.Compute[i].Execute(frame))
	}
	it.Parent.Execute(frame, store, then)
}
func (it NestedLoop) Execute(frame Frame, store store.Interface, then Callback) {
	// TODO deal with outer join cases
	it.Right.Execute(frame, store, func(frame Frame) {
		it.Left.Execute(frame, store, func(frame Frame) {
			// TODO output mark
			if it.Predicate.Execute(frame).(bool) {
				then(frame)
			}
		})
	})
}
func (it IndexLoop) Execute(frame Frame, store store.Interface, then Callback) {
	// TODO deal with outer join cases
	it.Right.Execute(frame, store, func(frame Frame) {
		it.Left.Execute(frame, store, func(frame Frame) {
			// TODO output mark
			if it.Predicate.Execute(frame).(bool) {
				then(frame)
			}
		})
	})
}
func (it HashJoin) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it Aggregate) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it Limit) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it Sort) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it SetOperation) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it CreateTempTable) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it GetTempTable) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it Insert) Execute(frame Frame, store store.Interface, then Callback) {
	key, value := marshal(it.Table, it.Key, it.Value, frame)
	store.Set(key, value)
	it.Parent.Execute(frame, store, then)
}
func (it Values) Execute(frame Frame, store store.Interface, then Callback) {
	for _, row := range it.Rows {
		for i, column := range row {
			frame.Set(it.Slots[i], column.Execute(frame))
		}
		it.Parent.Execute(frame, store, then)
	}
}
func (it Update) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it Delete) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}
func (it ExecuteDML) Execute(frame Frame, store store.Interface, then Callback) {
	switch dml := it.DML.(type) {
	case opt.CreateDatabase:
		meta.New(store).CreateDatabase(dml.Name...)
	case opt.CreateTable:
		// TODO implement ReplaceIfNotExists
		cat := meta.New(store)
		databaseName := dml.Name[:len(dml.Name)-1]
		tableName := dml.Name[len(dml.Name)-1]
		database := cat.Database(databaseName...)
		cat.CreateTable(database, tableName, dml.Names, dml.Schema, dml.PrimaryKey, dml.PartitionBy, dml.ClusterBy)
	case opt.CreateIndex:
		cat := meta.New(store)
		table := tableByName(cat, dml.TableName)
		schema := cat.Schema(table)
		columns := indexOfColumns(schema, dml.Columns)
		index := createIndexName(cat, dml.IndexName, table, columns)
		buildIndex(store, table, schema, index, columns)
	case opt.AlterTable:
		panic("TODO")
	case opt.Drop:
		panic("TODO")
	case opt.Rename:
		panic("TODO")
	}
	then(frame)
}
func (it CreateTableAs) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
}

func indexOfColumns(schema meta.Schema, names []string) []int {
	indexOf := func(name string) int {
		for j, candidate := range schema.Names {
			if name == candidate.Name {
				return j
			}
		}
		panic(name)
	}
	columns := make([]int, len(names))
	for i, c := range names {
		columns[i] = indexOf(c)
	}
	return columns
}
func tableByName(cat meta.Catalog, name []string) int64 {
	tableDatabaseName := name[:len(name)-1]
	tableName := name[len(name)-1]
	return cat.Table(cat.Database(tableDatabaseName...), tableName)
}
func createIndexName(cat meta.Catalog, name []string, table int64, columns []int) int64 {
	indexDatabaseName := name[:len(name)-1]
	indexName := name[len(name)-1]
	return cat.CreateIndex(cat.Database(indexDatabaseName...), indexName, table, columns)
}
func buildIndex(store store.Interface, table int64, schema meta.Schema, index int64, columns []int) {
	iter := tableScan(store, table)
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		row := unmarshalBytes(schema, iter)
		key := marshalIndexKey(index, columns, row, schema)
		store.Set(key, nil)
	}
}
func tableScan(store store.Interface, table int64) *pebble.Iterator {
	from, until := make([]byte, 8), make([]byte, 8)
	binary.LittleEndian.PutUint64(from[:], uint64(table))
	binary.LittleEndian.PutUint64(until[:], uint64(table)+1)
	return store.NewIter(&pebble.IterOptions{
		LowerBound: from,
		UpperBound: until,
	})
}
func unmarshalBytes(schema meta.Schema, iter *pebble.Iterator) [][]byte {
	row := make([][]byte, len(schema.Names))
	keyBytes := bytes.NewReader(iter.Key())
	keyBytes.Seek(8, io.SeekStart)
	for _, i := range schema.KeyColumns() {
		row[i] = schema.Types[i].UnmarshalBytes(keyBytes)
	}
	valueBytes := bytes.NewReader(iter.Value())
	for valueBytes.Len() > 0 {
		i := tuple.UnmarshalKey(valueBytes)
		row[i] = schema.Types[i].UnmarshalBytes(valueBytes)
	}
	return row
}
func marshalIndexKey(index int64, columns []int, row [][]byte, schema meta.Schema) []byte {
	var key bytes.Buffer
	binary.Write(&key, binary.LittleEndian, index)
	for _, i := range schema.IndexColumns(columns) {
		if row[i] == nil {
			panic("TODO") // TODO index null values
		}
		key.Write(row[i])
	}
	return key.Bytes()
}

func marshal(table int64, keySlots, valueSlots []Slot, frame Frame) (keyBytes, valueBytes []byte) {
	var key, value bytes.Buffer
	binary.Write(&key, binary.LittleEndian, table)
	for _, slot := range keySlots {
		frame.Type(slot).Marshal(frame.Get(slot), &key)
	}
	for column, slot := range valueSlots {
		if slot != -1 {
			tuple.MarshalKey(column, &value)
			frame.Type(slot).Marshal(frame.Get(slot), &value)
		}
	}
	return key.Bytes(), value.Bytes()
}
func unmarshal(keyBytes, valueBytes []byte, keySlots, valueSlots []Slot, frame Frame) {
	in := bytes.NewReader(keyBytes)
	in.Seek(8, io.SeekStart)
	for _, slot := range keySlots {
		frame.Set(slot, frame.Type(slot).Unmarshal(in))
	}
	for _, slot := range valueSlots {
		if slot != -1 {
			frame.SetNull(slot)
		}
	}
	in = bytes.NewReader(valueBytes)
	for in.Len() > 0 {
		column := tuple.UnmarshalKey(in)
		slot := valueSlots[column]
		if slot != -1 {
			frame.Set(slot, frame.Type(slot).Unmarshal(in))
		}
	}
}
