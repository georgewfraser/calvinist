package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/zetasql"
)

func TestCopyInSame(t *testing.T) {
	var ssp SSP
	// (LogicalGet)
	a := ssp.copyIn(expr(LogicalGet{}))
	b := ssp.copyIn(expr(LogicalGet{}))
	if a.groupID != b.groupID {
		t.Error(a.groupID, b.groupID)
	}
	if ssp.count != 1 {
		t.Error(ssp.count)
	}
	// (LogicalGet 1)
	var t1, t2 zetasql.TableRefProto
	var p1, p2 int64 = 1, 1
	t1.SerializationId = &p1
	t2.SerializationId = &p2
	a = ssp.copyIn(expr(LogicalGet{&t1}))
	b = ssp.copyIn(expr(LogicalGet{&t2}))
	if a.groupID != b.groupID {
		t.Error(a.groupID, b.groupID)
	}
	if ssp.count != 2 {
		t.Error(ssp.count)
	}
	// (LogicalProjection (LogicalGet 1))
	a = ssp.copyIn(expr(LogicalProjection{}, expr(LogicalGet{&t1})))
	b = ssp.copyIn(expr(LogicalProjection{}, expr(LogicalGet{&t2})))
	if a.groupID != b.groupID {
		t.Error(a.groupID, b.groupID)
	}
	if ssp.count != 3 {
		t.Error(ssp.count)
	}
}

func TestCopyInDifferent(t *testing.T) {
	var ssp SSP
	// (LogicalProjection (LogicalGet 1)) <> (LogicalProjection (LogicalGet 2))
	var t1, t2 zetasql.TableRefProto
	var p1, p2 int64 = 1, 2
	t1.SerializationId = &p1
	t2.SerializationId = &p2
	a := ssp.copyIn(expr(LogicalGet{&t1}))
	b := ssp.copyIn(expr(LogicalGet{&t2}))
	if a.groupID == b.groupID {
		t.Error(a.groupID, b.groupID)
	}
	if ssp.count != 2 {
		t.Error(ssp.count)
	}
}
