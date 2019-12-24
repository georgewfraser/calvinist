package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/zetasql"
)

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
	var t1, t2 zetasql.TableRefProto
	var p1, p2 int64 = 1, 1
	t1.SerializationId = &p1
	t2.SerializationId = &p2
	a = ssp.newGroup(makeExpr(LogicalGet{&t1}))
	b = ssp.newGroup(makeExpr(LogicalGet{&t2}))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
	// (LogicalProjection (LogicalGet 1))
	a = ssp.newGroup(makeExpr(LogicalProjection{}, makeExpr(LogicalGet{&t1})))
	b = ssp.newGroup(makeExpr(LogicalProjection{}, makeExpr(LogicalGet{&t2})))
	if a.parent != b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 3 {
		t.Error(len(ssp.groups))
	}
}

func TestCopyInDifferent(t *testing.T) {
	var ssp sspace
	// (LogicalProjection (LogicalGet 1)) <> (LogicalProjection (LogicalGet 2))
	var t1, t2 zetasql.TableRefProto
	var p1, p2 int64 = 1, 2
	t1.SerializationId = &p1
	t2.SerializationId = &p2
	a := ssp.newGroup(makeExpr(LogicalGet{&t1}))
	b := ssp.newGroup(makeExpr(LogicalGet{&t2}))
	if a.parent == b.parent {
		t.Error(a.parent, b.parent)
	}
	if len(ssp.groups) != 2 {
		t.Error(len(ssp.groups))
	}
}
