package mocks

import (
	"testing"

	"github.com/Azure/golua/lua"
)

func TestPutAndGet(t *testing.T) {
	store := Kvs()
	key, value := lua.String("foo"), lua.String("bar")
	store.Put("Test", key, value, 1)
	// Get exact version
	found := store.Get("Test", key, 1)
	if value != found.Value {
		t.Fail()
	}
	if found.Modified != 1 {
		t.Fail()
	}
	// Get latest version
	found = store.Get("Test", key, 2)
	if value != found.Value {
		t.Fail()
	}
	if found.Modified != 1 {
		t.Fail()
	}
	// Get nonexistant version
	found = store.Get("Test", key, 0)
	if found.Value != nil {
		t.Error("found", found.Value, "at version", found.Modified)
	}
	// Delete
	store.Delete("Test", key, 2)
	found = store.Get("Test", key, 2)
	if found.Value != nil {
		t.Error(found.Value, "was not deleted")
	}
}

func TestRange(t *testing.T) {
	store := Kvs()
	a, b, c := lua.String("a"), lua.String("b"), lua.String("c")
	x, y, z := lua.String("x"), lua.String("y"), lua.String("z")
	store.Put("Test", a, x, 1)
	store.Put("Test", b, y, 2)
	store.Put("Test", c, z, 3)
	tail := store.Range("Test", a, c, 3)
	if len(tail) != 2 {
		t.Error("tail has", len(tail), "elements")
	}
}
