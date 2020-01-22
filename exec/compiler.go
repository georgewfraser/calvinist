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
func Compile(query opt.OperatorExpr, cat meta.Catalog) Iterator {
	general := interpret(query, cat)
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
func interpret(query opt.OperatorExpr, cat meta.Catalog) Iterator {
	comp := compiler{cat: cat}
	it := comp.compileOperator(query, Output{})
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

// compile a specialized interpeter and load it as a Go plugin.
func compile(program ast.Expr) Iterator {
	panic("TODO")
}

type compiler struct {
	cat        meta.Catalog
	slots      int
	unassigned []*Slot
}

func (comp *compiler) compileOperator(e opt.OperatorExpr, parent Iterator) Iterator {
	switch op := e.Op.(type) {
	case opt.TableFreeScan:
		return TableFreeScan{parent}
	case opt.SeqScan:
		slots := comp.compileOffsets(op.Table.Parent.ColumnList)
		types := comp.compileTypes(op.Table.Parent.ColumnList)
		return SeqScan{parent, *op.Table.Table.SerializationId, slots, types}
	case opt.IndexScan:
		index := comp.cat.IndexFromRef(op.Index)
		equals := comp.compileNode(op.Equals)
		table := *op.Table.Table.SerializationId
		slots := comp.compileOffsets(op.Table.Parent.ColumnList)
		types := comp.compileTypes(op.Table.Parent.ColumnList)
		return IndexScan{parent, index, equals, table, slots, types}
	case opt.Filter:
		predicate := comp.compilePredicate(op.Predicates)
		parent = Filter{parent, predicate}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Project:
		compute := comp.compileNodes(op.Compute)
		slots := comp.compileOffsets(op.As)
		types := comp.compileTypes(op.As)
		parent = Project{parent, compute, slots, types}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.NestedLoop:
		left := comp.compileOperator(e.Inputs[0], Output{})
		right := comp.compileOperator(e.Inputs[1], Output{})
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.compileOffset(op.Mark)
		return NestedLoop{left, right, op.JoinType, predicate, mark}
	case opt.IndexLoop:
		index := comp.cat.IndexFromRef(op.Index)
		equals := comp.compileNode(op.Equals)
		table := *op.Table.Table.SerializationId
		slots := comp.compileOffsets(op.Table.Parent.ColumnList)
		types := comp.compileTypes(op.Table.Parent.ColumnList)
		left := IndexScan{Output{}, index, equals, table, slots, types}
		right := comp.compileOperator(e.Inputs[0], Output{})
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.compileOffset(op.Mark)
		return IndexLoop{left, right, op.JoinType, predicate, mark}
	case opt.HashJoin:
		left := comp.compileOperator(e.Inputs[0], Output{})
		right := comp.compileOperator(e.Inputs[1], Output{})
		hashLeft := comp.compileNodes(op.EquiLeft)
		hashRight := comp.compileNodes(op.EquiRight)
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.compileOffset(op.Mark)
		return HashJoin{left, right, hashLeft, hashRight, op.JoinType, predicate, mark}
	case opt.Aggregate:
		groupBy := comp.compileOffsets(op.GroupBy)
		aggregate := comp.compileOffsets(op.Aggregate)
		slots := comp.compileOffsets(op.As)
		parent = Aggregate{parent, groupBy, aggregate, op.AggregateFns, op.Distinct, op.IgnoreNulls, slots}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Limit:
		parent = Limit{parent, op.Limit, op.Offset}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Sort:
		parent = Sort{parent, comp.compileOffsets(op.OrderBy), op.Desc}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.SetOperation:
		left := comp.compileOperator(e.Inputs[0], Output{})
		right := comp.compileOperator(e.Inputs[1], Output{})
		return SetOperation{left, right, op.Operation, op.Distinct}
	case opt.CreateTempTable:
		parent = CreateTempTable{parent, op.Name}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.GetTempTable:
		return GetTempTable{*op.With.WithQueryName}
	case opt.Insert:
		parent = Insert{parent, *op.Table.Table.SerializationId}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Values:
		rows := make([][]Node, len(op.Rows))
		for i, row := range op.Rows {
			rows[i] = comp.compileNodes(row)
		}
		return Values{parent, rows, comp.compileOffsets(op.Schema)}
	case opt.Update:
		parent = Update{parent, comp.compileOffsets(op.Targets), comp.compileOffsets(op.Values)}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Delete:
		parent = Delete{parent, *op.Table.SerializationId}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.ExecuteDML:
		return ExecuteDML{op.DML}
	case opt.CreateTableAs:
		parent = CreateTableAs{parent, op.CreateTable}
		return comp.compileOperator(e.Inputs[0], parent)
	}
	panic(e.Op)
}

func (comp *compiler) compileOffset(c *zetasql.ResolvedColumnProto) Slot {
	if c == nil {
		return -1
	}
	if int(*c.ColumnId) > comp.slots {
		comp.slots = int(*c.ColumnId)
	}
	return Slot(*c.ColumnId)
}

func (comp *compiler) compileOffsets(cs []*zetasql.ResolvedColumnProto) []Slot {
	slots := make([]Slot, len(cs))
	for i, c := range cs {
		slots[i] = comp.compileOffset(c)
	}
	return slots
}

func (comp *compiler) compileType(c *zetasql.ResolvedColumnProto) meta.Type {
	return meta.TypeOf(c.Type)
}

func (comp *compiler) compileTypes(cs []*zetasql.ResolvedColumnProto) []meta.Type {
	types := make([]meta.Type, len(cs))
	for i, c := range cs {
		types[i] = comp.compileType(c)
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
		right = Call{opt.FN_AND, []Node{left, right}, []meta.Type{meta.BOOL, meta.BOOL}, meta.BOOL}
	}
	return right
}

func (comp *compiler) compileNode(e opt.ScalarExpr) Node {
	switch e := e.(type) {
	case opt.Literal:
		return Literal{e.Value}
	case opt.Column:
		return Get{comp.compileOffset(e.Column)}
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
