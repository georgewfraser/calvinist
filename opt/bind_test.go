package opt

import "testing"

func TestBindSimple(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalGet{})
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalGetType)
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindNested(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalProjection{}, makeExpr(LogicalGet{}))
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalProjectionType, makePattern(LeafType))
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindLeaf(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalGet{})
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LeafType)
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}
