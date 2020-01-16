package exec

import (
	"fmt"
	"go/ast"
	"go/parser"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/zetasql"
)

// Compile a SQL query into a Go plugin.
func Compile(query opt.OperatorExpr) Iterator {
	general := interpret(query)
	code, _ := parser.ParseExpr(fmt.Sprintf("%#v", general))
	special := specialize(code)
	return compile(special)
}

// interpret a SQL query.
// The interpeter will be expressed as a tree of AST nodes defined in ast.go.
// For example
//   select 10 + 10
// would be compiled into
//   Set{0, Call{FN_ADD, {Literal{10}, Literal{10}}, {INT32, INT32}, INT32}}
func interpret(query opt.OperatorExpr) Iterator {
	var comp compiler
	it := comp.compileInterpreter(query, Output{})
	for i, s := range comp.unassigned {
		*s = Slot(comp.slots + i + 1)
	}
	return it
}

// specialize an interpreter using partial evaluation.
// For example
//   Set{0, Call{FN_ADD, {Literal{10}, Literal{10}}, {INT32, INT32}, INT32}}
// would be specialized into
//   type frame struct { _0 int32 }
//   frame._0 = int32(10) + int32(10)
func specialize(program ast.Expr) ast.Expr {
	panic("TODO")
}

// compile a specialized interpeter and load it as a go plugin.
func compile(program ast.Expr) Iterator {
	panic("TODO")
}

type compiler struct {
	meta.Catalog
	slots      int
	unassigned []*Slot
}

func (comp *compiler) compileInterpreter(e opt.OperatorExpr, parent Iterator) Iterator {
	switch op := e.Op.(type) {
	case opt.TableFreeScan:
		return TableFreeScan{parent}
	case opt.SeqScan:
		slots := comp.offsets(op.Table.Parent.ColumnList)
		types := comp.types(op.Table.Parent.ColumnList)
		return SeqScan{parent, comp.Table(op.Table.Table), slots, types}
	case opt.IndexScan:
		index := comp.Index(op.Index)
		equals := comp.compileNode(op.Equals)
		table := comp.Table(op.Table.Table)
		slots := comp.offsets(op.Table.Parent.ColumnList)
		types := comp.types(op.Table.Parent.ColumnList)
		return IndexScan{parent, index, equals, table, slots, types}
	case opt.Filter:
		predicate := comp.compilePredicate(op.Predicates)
		parent = Filter{parent, predicate}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.Project:
		compute := comp.compileNodes(op.Compute)
		slots := comp.offsets(op.As)
		types := comp.types(op.As)
		parent = Project{parent, compute, slots, types}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.NestedLoop:
		left := comp.compileInterpreter(e.Inputs[0], Output{})
		right := comp.compileInterpreter(e.Inputs[1], Output{})
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.offset(op.Mark)
		return NestedLoop{left, right, op.JoinType, predicate, mark}
	case opt.IndexLoop:
		index := comp.Index(op.Index)
		equals := comp.compileNode(op.Equals)
		table := comp.Table(op.Table.Table)
		slots := comp.offsets(op.Table.Parent.ColumnList)
		types := comp.types(op.Table.Parent.ColumnList)
		left := IndexScan{Output{}, index, equals, table, slots, types}
		right := comp.compileInterpreter(e.Inputs[0], Output{})
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.offset(op.Mark)
		return IndexLoop{left, right, op.JoinType, predicate, mark}
	case opt.HashJoin:
		left := comp.compileInterpreter(e.Inputs[0], Output{})
		right := comp.compileInterpreter(e.Inputs[1], Output{})
		hashLeft := comp.compileNodes(op.EquiLeft)
		hashRight := comp.compileNodes(op.EquiRight)
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.offset(op.Mark)
		return HashJoin{left, right, hashLeft, hashRight, op.JoinType, predicate, mark}
	case opt.Aggregate:
		groupBy := comp.offsets(op.GroupBy)
		aggregate := comp.offsets(op.Aggregate)
		slots := comp.offsets(op.As)
		parent = Aggregate{parent, groupBy, aggregate, op.AggregateFns, op.Distinct, op.IgnoreNulls, slots}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.Limit:
		parent = Limit{parent, op.Limit, op.Offset}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.Sort:
		parent = Sort{parent, comp.offsets(op.OrderBy), op.Desc}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.SetOperation:
		left := comp.compileInterpreter(e.Inputs[0], Output{})
		right := comp.compileInterpreter(e.Inputs[1], Output{})
		return SetOperation{left, right, op.Operation, op.Distinct}
	case opt.CreateTempTable:
		parent = CreateTempTable{parent, op.Name}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.GetTempTable:
		return GetTempTable{*op.With.WithQueryName}
	case opt.Insert:
		parent = Insert{parent, comp.Table(op.Table.Table)}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.Values:
		rows := make([][]Node, len(op.Rows))
		for i, row := range op.Rows {
			rows[i] = comp.compileNodes(row)
		}
		return Values{parent, rows, comp.offsets(op.Schema)}
	case opt.Update:
		parent = Update{parent, comp.offsets(op.Targets), comp.offsets(op.Values)}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.Delete:
		parent = Delete{parent, comp.Table(op.Table)}
		return comp.compileInterpreter(e.Inputs[0], parent)
	case opt.ExecuteDML:
		return ExecuteDML{op.DML}
	case opt.CreateTableAs:
		parent = CreateTableAs{parent, op.CreateTable}
		return comp.compileInterpreter(e.Inputs[0], parent)
	}
	panic(e.Op)
}

func (comp *compiler) offset(c *zetasql.ResolvedColumnProto) Slot {
	if c == nil {
		return -1
	}
	if int(*c.ColumnId) > comp.slots {
		comp.slots = int(*c.ColumnId)
	}
	return Slot(*c.ColumnId)
}

func (comp *compiler) offsets(cs []*zetasql.ResolvedColumnProto) []Slot {
	slots := make([]Slot, len(cs))
	for i, c := range cs {
		slots[i] = comp.offset(c)
	}
	return slots
}

func (comp *compiler) typeOf(c *zetasql.ResolvedColumnProto) opt.Type {
	return opt.TypeOf(c.Type)
}

func (comp *compiler) types(cs []*zetasql.ResolvedColumnProto) []opt.Type {
	types := make([]opt.Type, len(cs))
	for i, c := range cs {
		types[i] = comp.typeOf(c)
	}
	return types
}

func (comp *compiler) compileNodes(es []opt.ScalarExpr) []Node {
	nodes := make([]Node, len(es))
	for i, e := range es {
		nodes[i] = comp.compileNode(e)
	}
	return nodes
}

func (comp *compiler) compilePredicate(ps []opt.ScalarExpr) Node {
	right := comp.compileNode(ps[len(ps)-1])
	for i := len(ps) - 2; i >= 0; i-- {
		left := comp.compileNode(ps[i])
		right = Call{opt.FN_AND, []Node{left, right}, []opt.Type{opt.BOOL, opt.BOOL}, opt.BOOL}
	}
	return right
}

func (comp *compiler) compileNode(e opt.ScalarExpr) Node {
	switch e := e.(type) {
	case opt.Literal:
		return Literal{e.Value}
	case opt.Column:
		return Get{comp.offset(e.Column)}
	case opt.Call:
		var call Call
		call.Function = e.Function
		call.Types = e.Types
		call.Returns = e.Returns
		call.Args = make([]Node, len(e.Args))
		for i, c := range e.Args {
			call.Args[i] = comp.compileNode(c)
		}
		return call
	case opt.Cast:
		return Cast{comp.compileNode(e.Value), e.From, e.To}
	default:
		panic(e)
	}
}
