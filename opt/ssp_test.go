package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
	"github.com/georgewfraser/calvinist/zetasql"
)

func createFakeSchema() meta.Catalog {
	cat := meta.New(store.Mock())
	createFakeTable("fake_table_1", cat)
	createFakeTable("fake_table_2", cat)
	return cat
}

func createFakeTable(name string, cat meta.Catalog) {
	cat.CreateTable(meta.RootDatabase, name, tuple.Names{tuple.Name{Name: "fake_column"}}, tuple.Schema{tuple.Column{Type: tuple.INT64}}, []int{0}, []int{0}, []int{})
	cat.PutTableCardinality(cat.Table(meta.RootDatabase, name), 1)
	cat.PutColumnUniqueCardinality(cat.Table(meta.RootDatabase, name), 0, 1)
}

func createFakeScan(tableName string, cat meta.Catalog) *zetasql.ResolvedTableScanProto {
	columnName := "fake_column"
	tableId := cat.Table(meta.RootDatabase, tableName)
	return &zetasql.ResolvedTableScanProto{
		Parent: &zetasql.ResolvedScanProto{
			ColumnList: []*zetasql.ResolvedColumnProto{
				&zetasql.ResolvedColumnProto{
					TableName: &tableName,
					Name:      &columnName,
					ColumnId:  &tableId, // This is a weird hack but OK for this test
				},
			},
		},
		Table: &zetasql.TableRefProto{
			Name:            &tableName,
			FullName:        &tableName,
			SerializationId: &tableId,
		},
	}
}

func TestCopyInSame(t *testing.T) {
	var ssp sspace
	ssp.cat = createFakeSchema()
	// (LogicalGet)
	a := ssp.newGroup(makeExpr(LogicalGet{}))
	b := ssp.newGroup(makeExpr(LogicalGet{}))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 1 {
		t.Error(len(ssp.groups))
	}
	// (LogicalGet 1)
	t1, t2 := createFakeScan("fake_table_1", ssp.cat), createFakeScan("fake_table_1", ssp.cat)
	a = ssp.newGroup(makeExpr(LogicalGet{t1}))
	b = ssp.newGroup(makeExpr(LogicalGet{t2}))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
	// (LogicalProject (LogicalGet 1))
	a = ssp.newGroup(makeExpr(LogicalProject{}, makeExpr(LogicalGet{t1})))
	b = ssp.newGroup(makeExpr(LogicalProject{}, makeExpr(LogicalGet{t2})))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 3 {
		t.Error(len(ssp.groups))
	}
}

func TestCopyInDifferent(t *testing.T) {
	var ssp sspace
	ssp.cat = createFakeSchema()
	// (LogicalProject (LogicalGet 1)) <> (LogicalProject (LogicalGet 2))
	t1, t2 := createFakeScan("fake_table_1", ssp.cat), createFakeScan("fake_table_2", ssp.cat)
	a := ssp.newGroup(makeExpr(LogicalGet{t1}))
	b := ssp.newGroup(makeExpr(LogicalGet{t2}))
	if a.parent == b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
}
