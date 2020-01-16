package exec

import (
	"github.com/georgewfraser/calvinist/opt"
)

//go:generate go run ../gen
//go:generate go fmt node.gen.go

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
		Function opt.Function
		Args     []Node
		Types    []opt.Type
		Returns  opt.Type
	}

	Cast struct {
		Value    Node
		From, To opt.Type
	}
)

func (node Literal) Execute(frame Frame) interface{} {
	return node.Value
}

func (node Get) Execute(frame Frame) interface{} {
	return frame.Get(node.Slot)
}

func (node Cast) Execute(frame Frame) interface{} {
	panic("TODO")
}
