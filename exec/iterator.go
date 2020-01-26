package exec

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"math/rand"
	"time"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/store"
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
	Type(Slot) meta.Type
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
		Slots  []Slot
	}

	IndexScan struct {
		Parent Iterator
		Index  int64
		Equals Node
		Table  int64
		Slots  []Slot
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
		Left      IndexScan
		Right     Iterator
		JoinType  opt.JoinType
		Predicate Node
		Mark      Slot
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
		// Value[i] == -1 indicates position i in the tuple is nil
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
		put(frame, it.Slots, iter.Value())
		it.Parent.Execute(frame, store, then)
	}
}
func (it IndexScan) Execute(frame Frame, store store.Interface, then Callback) {
	// The index is a map (indexId, indexColumn, clusterByColumns, otherPrimaryKeyColumns) -> nil
	// The table is a map (tableId, clusterByColumns, otherPrimaryKeyColumns) -> value
	// Compute (indexId, indexColumn)
	indexColumn := marshal(it.Equals.Execute(frame))
	indexPrefix := make([]byte, len(indexColumn)+8)
	binary.LittleEndian.PutUint64(indexPrefix, uint64(it.Index))
	copy(indexPrefix[8:], indexColumn)
	// Iterate over the part of the tablespace with prefix (indexId, indexColumn), which is the index range we're interested in
	iter := store.NewIter(&pebble.IterOptions{
		LowerBound: indexPrefix,
	})
	defer iter.Close()
	for iter.First(); iter.Valid(); iter.Next() {
		indexKey := iter.Key()
		if !bytes.HasPrefix(indexKey, indexPrefix) {
			return
		}
		// Extract (clusterByColumns, otherPrimaryKeyColumns) from the index key
		indexSuffix := indexKey[len(indexPrefix):]
		// Compute (tableId, clusterByColumns, otherPrimaryKeyColumns)
		tableKey := make([]byte, len(indexKey)-len(indexPrefix)+8)
		binary.LittleEndian.PutUint64(tableKey, uint64(it.Table))
		copy(tableKey[8:], indexSuffix)
		// Look up a row in the table
		tableValue, err := store.Get(tableKey)
		if err != nil {
			panic(err)
		}
		// Execute the parent operator
		put(frame, it.Slots, tableValue)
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
	var key, value bytes.Buffer
	binary.Write(&key, binary.LittleEndian, it.Table)
	get(frame, it.Key, &key)
	get(frame, it.Value, &value)
	store.Set(key.Bytes(), value.Bytes())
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
		meta.New(store).CreateTable(dml.Name, dml.Columns, dml.PrimaryKey, dml.PartitionBy, dml.ClusterBy)
	case opt.CreateIndex:
		panic("TODO")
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

func marshal(value interface{}) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, value)
	return buf.Bytes()
}

func get(frame Frame, slots []Slot, buf *bytes.Buffer) {
	for _, s := range slots {
		// TODO deal with nulls somehow
		switch frame.Type(s) {
		case meta.INT64, meta.BOOL, meta.DOUBLE, meta.ENUM:
			binary.Write(buf, binary.LittleEndian, frame.Get(s))
		case meta.NUMERIC:
			bs := frame.Get(s).(*big.Int).Bytes()
			writeBytes(buf, bs)
		case meta.DATE, meta.TIMESTAMP:
			bs, _ := frame.Get(s).(time.Time).MarshalBinary()
			writeBytes(buf, bs)
		case meta.STRING:
			bs := []byte(frame.Get(s).(string))
			writeBytes(buf, bs)
		case meta.BYTES:
			bs := frame.Get(s).([]byte)
			writeBytes(buf, bs)
		case meta.ARRAY:
			panic("TODO")
		case meta.STRUCT:
			panic("TODO")
		case meta.PROTO:
			panic("TODO")
		}
	}
}

func put(frame Frame, slots []Slot, tuple []byte) {
	buf := bytes.NewReader(tuple)
	for _, s := range slots {
		switch frame.Type(s) {
		case meta.INT64:
			var cell int64
			binary.Read(buf, binary.LittleEndian, &cell)
			frame.Set(s, cell)
		case meta.BOOL:
			var cell bool
			binary.Read(buf, binary.LittleEndian, &cell)
			frame.Set(s, cell)
		case meta.DOUBLE:
			var cell float64
			binary.Read(buf, binary.LittleEndian, &cell)
			frame.Set(s, cell)
		case meta.ENUM:
			var cell int32
			binary.Read(buf, binary.LittleEndian, &cell)
			frame.Set(s, cell)
		case meta.NUMERIC:
			var cell big.Int
			new(big.Int).SetBytes(readBytes(buf))
			frame.Set(s, &cell)
		case meta.DATE, meta.TIMESTAMP:
			var cell time.Time
			cell.UnmarshalBinary(readBytes(buf))
			frame.Set(s, &cell)
		case meta.STRING:
			cell := string(readBytes(buf))
			frame.Set(s, cell)
		case meta.BYTES:
			cell := readBytes(buf)
			frame.Set(s, cell)
		case meta.ARRAY:
			panic("TODO")
		case meta.STRUCT:
			panic("TODO")
		case meta.PROTO:
			panic("TODO")
		}
	}
}

func writeBytes(buf *bytes.Buffer, bs []byte) {
	err := binary.Write(buf, binary.LittleEndian, int32(len(bs)))
	if err != nil {
		panic(err)
	}
	n, err := buf.Write(bs)
	if err != nil {
		panic(err)
	}
	if n != len(bs) {
		panic(n)
	}
}

func readBytes(buf *bytes.Reader) []byte {
	var length int32
	binary.Read(buf, binary.LittleEndian, &length)
	bs := make([]byte, length)
	n, err := buf.Read(bs)
	if err != nil {
		panic(err)
	}
	if int32(n) != length {
		panic(n)
	}
	return bs
}
