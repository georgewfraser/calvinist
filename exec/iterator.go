package exec

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"time"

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
		Types  []meta.Type
	}

	IndexScan struct {
		Parent Iterator
		Index  int
		Equals Node
		Table  int64
		Slots  []Slot
		Types  []meta.Type
	}

	Filter struct {
		Parent    Iterator
		Predicate Node
	}

	Project struct {
		Parent  Iterator
		Compute []Node
		Slots   []Slot
		Types   []meta.Type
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
	from, until := make([]byte, 4), make([]byte, 4)
	binary.LittleEndian.PutUint32(from[:], uint32(it.Table))
	binary.LittleEndian.PutUint32(until[:], uint32(it.Table+1))
	var value []byte
	for bytes.Compare(from, until) < 0 {
		from, value = store.Next(from)
		decodeTuple(value, it.Types, frame, it.Slots)
		it.Parent.Execute(frame, store, then)
	}
}
func (it IndexScan) Execute(frame Frame, store store.Interface, then Callback) {
	find := it.Equals.Execute(frame)
	prefix := encodeKey(it.Index, find)
	from := prefix
	until := nextKey(from)
	for bytes.Compare(from, until) < 0 {
		from, _ = store.Next(from)
		suffix := decodeIndex(prefix, from)
		value := store.Get(suffix)
		if value != nil {
			decodeTuple(value, it.Types, frame, it.Slots)
			it.Parent.Execute(frame, store, then)
		}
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
	panic("TODO")
}
func (it Values) Execute(frame Frame, store store.Interface, then Callback) {
	panic("TODO")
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

func decodeTuple(value []byte, types []meta.Type, frame Frame, slots []Slot) {
	panic("TODO")
}

func encodeKey(table int, value interface{}) []byte {
	panic("TODO")
}

func encodeIndex(prefix, suffix []byte) []byte {
	panic("TODO")
}

func decodeIndex(prefix, key []byte) []byte {
	panic("TODO")
}

func nextKey(key []byte) []byte {
	panic("TODO")
}
