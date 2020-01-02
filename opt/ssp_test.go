package opt

import (
	"fmt"
	"testing"

	"github.com/georgewfraser/calvinist/zetasql"
)

func fakeTable(id int64) *zetasql.ResolvedTableScanProto {
	var t zetasql.ResolvedTableScanProto
	name := fmt.Sprintf("fake%d", id)
	globalStats[name] = 100
	t.Parent = &zetasql.ResolvedScanProto{
		ColumnList: []*zetasql.ResolvedColumnProto{
			fakeColumn(name, id),
		},
	}
	t.Table = &zetasql.TableRefProto{
		Name: &name,
	}
	t.Table.SerializationId = &id
	return &t
}
func fakeColumn(tableName string, id int64) *zetasql.ResolvedColumnProto {
	name := fmt.Sprintf("fake%d", id)
	return &zetasql.ResolvedColumnProto{
		TableName: &tableName,
		Name:      &name,
		ColumnId:  &id,
	}
}

func TestCopyInSame(t *testing.T) {
	var ssp sspace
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
	t1, t2 := fakeTable(1), fakeTable(1)
	a = ssp.newGroup(makeExpr(LogicalGet{t1, nil}))
	b = ssp.newGroup(makeExpr(LogicalGet{t2, nil}))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
	// (LogicalProject (LogicalGet 1))
	a = ssp.newGroup(makeExpr(LogicalProject{}, makeExpr(LogicalGet{t1, nil})))
	b = ssp.newGroup(makeExpr(LogicalProject{}, makeExpr(LogicalGet{t2, nil})))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 3 {
		t.Error(len(ssp.groups))
	}
}

func TestCopyInDifferent(t *testing.T) {
	var ssp sspace
	// (LogicalProject (LogicalGet 1)) <> (LogicalProject (LogicalGet 2))
	t1, t2 := fakeTable(1), fakeTable(2)
	a := ssp.newGroup(makeExpr(LogicalGet{t1, nil}))
	b := ssp.newGroup(makeExpr(LogicalGet{t2, nil}))
	if a.parent == b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
}
