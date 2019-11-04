package storage

import (
	"bytes"
	"os"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/txns"
)

func TestPebbleIter(t *testing.T) {
	dir := "../.rocksdb/TestPebbleIter"
	db := newDB(dir)
	defer cleanup(dir)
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
	dir := "../.rocksdb/TestScan"
	defer cleanup(dir)
	listener, server := mocks.RpcServer(globals.DefaultPort)
	defer listener.Close()
	db := NewLocal(0, dir, server)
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
	scan := db.Scan(rowA.Key, rowB.Key)
	if len(scan) != 1 {
		t.Fatal(len(scan))
	}
}

func TestWriteRead(t *testing.T) {
	dir := "../.rocksdb/TestWriteRead"
	defer cleanup(dir)
	listener, server := mocks.RpcServer(globals.DefaultPort)
	defer listener.Close()
	local := NewLocal(0, dir, server)
	defer local.Close()
	var foo txns.Row
	foo.Key.Table = 1
	foo.Key.Key = []byte("foo")
	foo.Value.Value = []byte("bar")
	local.Put(foo)
	get := local.Get(foo.Key)
	if get.String() != "1.foo = bar" {
		t.Error(get.String())
	}
	var Foo txns.Row
	Foo.Key.Table = 1
	Foo.Key.Key = []byte("Foo")
	Foo.Value.Value = []byte("Bar")
	local.Put(Foo)
	if bytes.Compare(Foo.Key.Encode(), foo.Key.Encode()) >= 0 {
		panic("out of order")
	}
	found := local.Scan(Foo.Key, foo.Key)
	if len(found) != 1 {
		t.Error(len(found))
	}
	if found[0].String() != "1.Foo = Bar" {
		t.Error(found[0].String())
	}
}

func cleanup(dir string) {
	os.RemoveAll(dir)
}
