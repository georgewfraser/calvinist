package exec

import (
	"github.com/georgewfraser/calvinist/meta"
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
		Types    []meta.Type
		Returns  meta.Type
	}

	Cast struct {
		Value    Node
		From, To meta.Type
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

func (node Call) CASE_NO_VALUE(frame Frame) interface{} {
	for i := 0; i < len(node.Args)-1; i += 2 {
		condition := node.Args[i].Execute(frame)
		if condition != nil && condition.(bool) {
			return node.Args[i+1].Execute(frame)
		}
	}
	return node.Args[len(node.Args)-1].Execute(frame)
}

func (node Call) COALESCE(frame Frame) interface{} {
	for _, arg := range node.Args {
		value := arg.Execute(frame)
		if value != nil {
			return value
		}
	}
	return nil
}
