package storage

import (
	"bytes"
	"testing"

	"github.com/georgewfraser/hobbes/config"
)

const table = 100

func TestWriteRead(t *testing.T) {
	var foo Row
	foo.Key.Table = table
	foo.Key.Key = []byte("foo")
	foo.Value.Value = []byte("bar")
	Put(config.Default.Store, foo)
	get := Get(config.Default.Store, foo.Key)
	if get.String() != "100.foo = bar" {
		t.Error(get.String())
	}
	var Foo Row
	Foo.Key.Table = table
	Foo.Key.Key = []byte("Foo")
	Foo.Value.Value = []byte("Bar")
	Put(config.Default.Store, Foo)
	scan := Scan(config.Default.Store, Foo.Key, foo.Key)
	defer scan.Close()
	if bytes.Compare(Foo.Key.Encode(), foo.Key.Encode()) >= 0 {
		panic("out of order")
	}
	var found []Row
	for scan.First(); scan.Valid(); scan.Next() {
		key := DecodeKey(scan.Key())
		value := DecodeValue(scan.Value())
		row := Row{
			Key:   key,
			Value: value,
		}
		found = append(found, row)
	}
	if len(found) != 1 {
		t.Error(len(found))
	}
	if found[0].String() != "100.Foo = Bar" {
		t.Error(found[0].String())
	}
}
