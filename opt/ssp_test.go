package opt

import (
	"fmt"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zetasql"
)

func fakeTable(id int64, cat meta.Catalog) *zetasql.ResolvedTableScanProto {
	var t zetasql.ResolvedTableScanProto
	name := fmt.Sprintf("fake%d", id)
	t.Parent = &zetasql.ResolvedScanProto{
		ColumnList: []*zetasql.ResolvedColumnProto{
			fakeColumn(name, id, cat),
		},
	}
	t.Table = &zetasql.TableRefProto{
		Name:     &name,
		FullName: &name,
	}
	t.Table.SerializationId = &id
	cat.CreateTable([]string{name}, []meta.Column{meta.Column{Name: name, Type: meta.INT64}}, []int{0}, []int{0}, []int{})
	cat.PutTableCardinality(cat.Table(name), 1)
	cat.PutColumnUniqueCardinality(cat.Table(name), cat.Column(cat.Table(name), name), 1)
	return &t
}
func fakeColumn(tableName string, id int64, cat meta.Catalog) *zetasql.ResolvedColumnProto {
	name := fmt.Sprintf("fake%d", id)
	return &zetasql.ResolvedColumnProto{
		TableName: &tableName,
		Name:      &name,
		ColumnId:  &id,
	}
}

func TestCopyInSame(t *testing.T) {
	var ssp sspace
	ssp.cat = meta.New(store.Mock())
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
	t1, t2 := fakeTable(1, ssp.cat), fakeTable(1, ssp.cat)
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
	ssp.cat = meta.New(store.Mock())
	// (LogicalProject (LogicalGet 1)) <> (LogicalProject (LogicalGet 2))
	t1, t2 := fakeTable(1, ssp.cat), fakeTable(2, ssp.cat)
	a := ssp.newGroup(makeExpr(LogicalGet{t1}))
	b := ssp.newGroup(makeExpr(LogicalGet{t2}))
	if a.parent == b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
}
