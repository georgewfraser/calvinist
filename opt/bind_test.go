package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
)

func TestBindSimple(t *testing.T) {
	var ssp sspace
	ssp.cat = meta.New(store.Mock())
	expr := makeExpr(LogicalGet{})
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalGetType)
	binds := pat.bind(mexpr, &ssp)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindNested(t *testing.T) {
	var ssp sspace
	ssp.cat = meta.New(store.Mock())
	expr := makeExpr(LogicalProject{}, makeExpr(LogicalGet{}))
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LogicalProjectType, makePattern(LeafType))
	binds := pat.bind(mexpr, &ssp)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}

func TestBindLeaf(t *testing.T) {
	var ssp sspace
	ssp.cat = meta.New(store.Mock())
	expr := makeExpr(LogicalGet{})
	mexpr := ssp.newGroup(expr)
	pat := makePattern(LeafType)
	binds := pat.bind(mexpr, &ssp)
	if len(binds) != 1 {
		t.Error(len(binds))
	}
}
