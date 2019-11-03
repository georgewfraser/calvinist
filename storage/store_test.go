package storage

import (
	"bytes"
	"os"
	"testing"

	"github.com/georgewfraser/hobbes/txns"
)

const table = 100

func TestWriteRead(t *testing.T) {
	dir := "../.rocksdb/TestWriteRead"
	defer cleanup(dir)
	local := NewLocal(dir, 0)
	var foo txns.Row
	foo.Key.Table = table
	foo.Key.Key = []byte("foo")
	foo.Value.Value = []byte("bar")
	local.Put(foo)
	get := local.Get(foo.Key)
	if get.String() != "100.foo = bar" {
		t.Error(get.String())
	}
	var Foo txns.Row
	Foo.Key.Table = table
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
	if found[0].String() != "100.Foo = Bar" {
		t.Error(found[0].String())
	}
}

func cleanup(dir string) {
	os.RemoveAll(dir)
}
