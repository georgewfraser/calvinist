package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/zetasql"
)

func fakeTable(id int64) *zetasql.ResolvedTableScanProto {
	var t zetasql.ResolvedTableScanProto
	t.Parent = &zetasql.ResolvedScanProto{}
	t.Table = &zetasql.TableRefProto{}
	t.Table.SerializationId = &id
	return &t
}

func TestCopyInSame(t *testing.T) {
	var ssp sspace
	// (LogicalGet)
	a := ssp.newGroup(makeExpr(LogicalGet{}, emptyScope))
	b := ssp.newGroup(makeExpr(LogicalGet{}, emptyScope))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 1 {
		t.Error(len(ssp.groups))
	}
	// (LogicalGet 1)
	t1, t2 := fakeTable(1), fakeTable(1)
	a = ssp.newGroup(makeExpr(LogicalGet{t1, nil}, emptyScope))
	b = ssp.newGroup(makeExpr(LogicalGet{t2, nil}, emptyScope))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
	// (LogicalProject (LogicalGet 1))
	a = ssp.newGroup(makeExpr(LogicalProject{}, emptyScope, makeExpr(LogicalGet{t1, nil}, emptyScope)))
	b = ssp.newGroup(makeExpr(LogicalProject{}, emptyScope, makeExpr(LogicalGet{t2, nil}, emptyScope)))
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
	a := ssp.newGroup(makeExpr(LogicalGet{t1, nil}, emptyScope))
	b := ssp.newGroup(makeExpr(LogicalGet{t2, nil}, emptyScope))
	if a.parent == b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
}
