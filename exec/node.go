package exec

import (
	"math/big"
	"time"

	"github.com/georgewfraser/calvinist/opt"
)

type Slot int

type Node interface {
	Execute(Frame) interface{}
}

type (
	Literal struct {
		Value interface{}
	}

	Get struct {
		Slot
	}

	Call struct {
		Fn      opt.Function
		Args    []Node
		Types   []opt.Type
		Returns opt.Type
	}

	Cast struct {
		Value Node
		Type  opt.Type
	}
)

func (node Literal) Execute(frame Frame) interface{} {
	return node.Value
}

func (node Get) Execute(frame Frame) interface{} {
	return frame.Get(node.Slot)
}

func (node Call) Execute(frame Frame) interface{} {
	switch node.Fn {
	case opt.FN_ADD:
		switch node.Returns {
		case opt.INT32:
			return node.Args[0].Execute(frame).(int32) + node.Args[1].Execute(frame).(int32)
		case opt.INT64:
			return node.Args[0].Execute(frame).(int64) + node.Args[1].Execute(frame).(int64)
		default:
			panic(node.Returns)
		}
	case opt.FN_EQUAL:
		switch node.Types[0] {
		case opt.INT32:
			return node.Args[0].Execute(frame).(int32) == node.Args[1].Execute(frame).(int32)
		case opt.INT64:
			return node.Args[0].Execute(frame).(int64) == node.Args[1].Execute(frame).(int64)
		default:
			panic(node.Types[0])
		}
	default:
		panic(node.Fn)
	}
}

func (node Cast) Execute(frame Frame) interface{} {
	value := node.Value.Execute(frame)
	switch node.Type {
	case opt.INT32:
		return value.(int32)
	case opt.INT64:
		return value.(int64)
	case opt.UINT32:
		return value.(uint32)
	case opt.UINT64:
		return value.(uint64)
	case opt.BOOL:
		return value.(bool)
	case opt.FLOAT:
		return value.(float32)
	case opt.DOUBLE:
		return value.(float64)
	case opt.STRING:
		return value.(string)
	case opt.BYTES:
		return value.([]byte)
	case opt.DATE:
	case opt.TIMESTAMP:
		return value.(time.Time)
	case opt.ENUM:
		return value.(int)
	case opt.ARRAY:
	case opt.STRUCT:
	case opt.PROTO:
	case opt.TIME:
	case opt.DATETIME:
	case opt.GEOGRAPHY:
	case opt.NUMERIC:
		return value.(big.Float)
	}
	panic(node.Type)
}
