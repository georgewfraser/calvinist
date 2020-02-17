package exec

import (
	"fmt"
	"go/ast"
	"go/parser"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zetasql"
)

// Compile a SQL query into a Go plugin.
func Compile(query opt.OperatorExpr, cat meta.Catalog) Iterator {
	general, _ := interpret(query, cat)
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
func interpret(query opt.OperatorExpr, cat meta.Catalog) (main Iterator, slots []tuple.Type) {
	comp := compiler{cat: cat}
	it := comp.compileOperator(query, Output{})
	for _, slot := range comp.unassigned {
		comp.slots = append(comp.slots, slot.slot)
		*slot.reference = Slot(len(comp.slots))
	}
	return it, comp.slots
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
	slots      []tuple.Type
	unassigned []unassigned
}

type unassigned struct {
	reference *Slot
	slot      tuple.Type
}

func (comp *compiler) compileOperator(e opt.OperatorExpr, parent Iterator) Iterator {
	switch op := e.Op.(type) {
	case opt.TableFreeScan:
		return TableFreeScan{parent}
	case opt.SeqScan:
		key := comp.compileOffsets(comp.tableKey(op.Table))
		value := comp.compileOffsets(comp.removeTableKey(op.Table, op.Table.Parent.ColumnList))
		return SeqScan{parent, *op.Table.Table.SerializationId, key, value}
	case opt.IndexScan:
		return comp.compileIndexScan(op, parent)
	case opt.Filter:
		predicate := comp.compilePredicate(op.Predicates)
		parent = Filter{parent, predicate}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.Project:
		compute := comp.compileNodes(op.Compute)
		slots := comp.compileOffsets(op.As)
		parent = Project{parent, compute, slots}
		return comp.compileOperator(e.Inputs[0], parent)
	case opt.NestedLoop:
		left := comp.compileOperator(e.Inputs[0], Output{})
		right := comp.compileOperator(e.Inputs[1], Output{})
		predicate := comp.compilePredicate(op.Predicates)
		mark := comp.compileOffset(op.Mark)
		return NestedLoop{left, right, op.JoinType, predicate, mark}
	case opt.IndexLoop:
		left := comp.compileIndexScan(op.IndexScan, Output{})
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
		key := comp.compileOffsets(comp.tableKey(op.Table))
		value := comp.compileOffsets(comp.removeTableKey(op.Table, op.Columns))
		if len(key) == 0 {
			panic("empty key")
		}
		parent = Insert{parent, *op.Table.Table.SerializationId, key, value}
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

func (comp *compiler) compileIndexScan(op opt.IndexScan, parent Iterator) Iterator {
	table := *op.Table.Table.SerializationId
	columns := comp.columns(table, op.Index)
	schema := comp.cat.Schema(table)
	if equalsColumns(columns, schema.ClusterBy) {
		equals := comp.compileNodes(op.Equals)
		key := comp.compileOffsets(comp.tableKey(op.Table))
		value := comp.compileOffsets(comp.removeTableKey(op.Table, op.Table.Parent.ColumnList))
		return ClusteredIndexScan{parent, equals, table, key, value}
	}
	for index, indexColumns := range comp.cat.Indexes(table) {
		if equalsColumns(columns, indexColumns) {
			equals := comp.compileNodes(op.Equals)
			key := comp.compileOffsets(comp.tableKey(op.Table))
			value := comp.compileOffsets(comp.removeTableKey(op.Table, op.Table.Parent.ColumnList))
			return IndexScan{parent, index, equals, table, key, value}
		}
	}
	panic("no index")
}

func (comp *compiler) compileOffset(c *zetasql.ResolvedColumnProto) Slot {
	if c == nil {
		return -1
	}
	for len(comp.slots) <= int(*c.ColumnId) {
		comp.slots = append(comp.slots, tuple.Type{Kind: tuple.UNKNOWN})
	}
	comp.slots[*c.ColumnId] = opt.TypeOf(c.Type)
	return Slot(*c.ColumnId)
}

func (comp *compiler) compileOffsets(cs []*zetasql.ResolvedColumnProto) []Slot {
	slots := make([]Slot, len(cs))
	for i, c := range cs {
		slots[i] = comp.compileOffset(c)
	}
	return slots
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
		right = Call{opt.FN_AND, []Node{left, right}, []tuple.Type{tuple.Type{Kind: tuple.BOOL}, tuple.Type{Kind: tuple.BOOL}}, tuple.Type{Kind: tuple.BOOL}}
	}
	return right
}

func (comp *compiler) compileNode(e opt.ScalarExpr) Node {
	switch e := e.(type) {
	case opt.Literal:
		return Literal{e.Value, e.Type()}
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

func (comp *compiler) tableKey(table *zetasql.ResolvedTableScanProto) []*zetasql.ResolvedColumnProto {
	var columns []*zetasql.ResolvedColumnProto
	schema := comp.cat.Schema(*table.Table.SerializationId)
	keyBy := schema.KeyColumns()
	for _, k := range keyBy {
		columns = append(columns, findColumn(table.Parent.ColumnList, schema.Names[k]))
	}
	return columns
}

func (comp *compiler) removeTableKey(table *zetasql.ResolvedTableScanProto, columns []*zetasql.ResolvedColumnProto) []*zetasql.ResolvedColumnProto {
	var value []*zetasql.ResolvedColumnProto
	schema := comp.cat.Schema(*table.Table.SerializationId)
	isKey := func(c *zetasql.ResolvedColumnProto) bool {
		for _, i := range schema.ClusterBy {
			if schema.Names[i].Name == *c.Name {
				return true
			}
		}
		for _, i := range schema.PrimaryKey {
			if schema.Names[i].Name == *c.Name {
				return true
			}
		}
		return false
	}
	for _, c := range columns {
		if !isKey(c) {
			value = append(value, c)
		}
	}
	return value
}

func (comp *compiler) columns(table int64, cs []*zetasql.ResolvedColumnProto) []int {
	schema := comp.cat.Schema(table)
	is := make([]int, len(cs))
	for i, c := range cs {
		is[i] = findIndex(schema.Names, c)
	}
	return is
}

func findIndex(names []tuple.Name, column *zetasql.ResolvedColumnProto) int {
	for i, name := range names {
		if name.Name == *column.Name {
			return i
		}
	}
	panic(column)
}

func findColumn(cs []*zetasql.ResolvedColumnProto, name tuple.Name) *zetasql.ResolvedColumnProto {
	for _, candidate := range cs {
		if name.Name == *candidate.Name {
			return candidate
		}
	}
	panic(name)
}

func equalsColumns(xs, ys []int) bool {
	if len(xs) != len(ys) {
		return false
	}
	for i := range xs {
		if xs[i] != ys[i] {
			return false
		}
	}
	return true
}
