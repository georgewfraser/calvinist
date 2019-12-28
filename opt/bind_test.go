package opt

import "testing"

func TestBindSimple(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalGet{}, emptyScope)
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalGetType)
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindNested(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalProject{}, emptyScope, makeExpr(LogicalGet{}, emptyScope))
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalProjectType, makePattern(LeafType))
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindLeaf(t *testing.T) {
	var ssp sspace
	expr := makeExpr(LogicalGet{}, emptyScope)
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LeafType)
	binds := bind(&ssp, mexpr, pat)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}
