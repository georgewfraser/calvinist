package store

import (
	"bytes"
	"os"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/txns"
)

func TestPebbleIter(t *testing.T) {
	dir := "../.rocksdb"
	db := newDB(dir)
	defer os.RemoveAll(dir)
	a, b := []byte("a"), []byte("b")
	A, B := []byte("A"), []byte("B")
	db.Set(a, A, &writeAsync)
	db.Set(b, B, &writeAsync)
	iter := db.NewIter(&pebble.IterOptions{
		LowerBound: a,
		UpperBound: b,
	})
	defer iter.Close()
	if !iter.First() {
		t.Fatal("no first value")
	}
	if !iter.Valid() {
		t.Fatal("invalid")
	}
	if !bytes.Equal(iter.Key(), a) {
		t.Fatal(string(iter.Key()))
	}
	if !bytes.Equal(iter.Value(), A) {
		t.Fatal(string(iter.Value()))
	}
}

func TestScan(t *testing.T) {
	dir := "../.rocksdb"
	defer os.RemoveAll(dir)
	db := NewStorage(0, dir)
	defer db.Close()
	a, b := []byte("a"), []byte("b")
	A, B := []byte("A"), []byte("B")
	var rowA txns.Row
	rowA.Key.Table = 1
	rowA.Key.Key = a
	rowA.Value.Value = A
	db.Put(rowA)
	var rowB txns.Row
	rowB.Key.Table = 1
	rowB.Key.Key = b
	rowB.Value.Value = B
	db.Put(rowB)
	var scan []txns.Row
	db.Scan(ScanArgs{rowA.Key, rowB.Key}, &scan)
	if len(scan) != 1 {
		t.Fatal(len(scan))
	}
}

func TestWriteRead(t *testing.T) {
	dir := "../.rocksdb"
	defer os.RemoveAll(dir)
	db := NewStorage(0, dir)
	defer db.Close()
	var foo txns.Row
	foo.Key.Table = 1
	foo.Key.Key = []byte("foo")
	foo.Value.Value = []byte("bar")
	db.Put(foo)
	var get txns.Row
	db.Get(foo.Key, &get)
	if get.String() != "1.foo = bar" {
		t.Error(get.String())
	}
	var Foo txns.Row
	Foo.Key.Table = 1
	Foo.Key.Key = []byte("Foo")
	Foo.Value.Value = []byte("Bar")
	db.Put(Foo)
	if bytes.Compare(Foo.Key.Encode(), foo.Key.Encode()) >= 0 {
		panic("out of order")
	}
	var found []txns.Row
	db.Scan(ScanArgs{Foo.Key, foo.Key}, &found)
	if len(found) != 1 {
		t.Error(len(found))
	}
	if found[0].String() != "1.Foo = Bar" {
		t.Error(found[0].String())
	}
}
