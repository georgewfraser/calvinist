package kvsmock

import (
	"bytes"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	store := Mem()
	key, value := []byte("foo"), []byte("bar")
	store.Put(key, value, 1)
	// Get exact version
	found := store.Get(key, 1)
	if !bytes.Equal(value, found.Value) {
		t.Fail()
	}
	if found.Modified != 1 {
		t.Fail()
	}
	// Get latest version
	found = store.Get(key, 2)
	if !bytes.Equal(value, found.Value) {
		t.Fail()
	}
	if found.Modified != 1 {
		t.Fail()
	}
	// Get nonexistant version
	found = store.Get(key, 0)
	if found.Value != nil {
		t.Error("found", string(found.Value), "at version", found.Modified)
	}
	// Delete
	store.Delete(key, 2)
	found = store.Get(key, 2)
	if found.Value != nil {
		t.Error(string(found.Value), "was not deleted")
	}
}

func TestRange(t *testing.T) {
	store := Mem()
	a, b, c := []byte("a"), []byte("b"), []byte("c")
	x, y, z := []byte("x"), []byte("y"), []byte("z")
	store.Put(a, x, 1)
	store.Put(b, y, 2)
	store.Put(c, z, 3)
	tail := store.Range(a, c, 3)
	if len(tail) != 2 {
		t.Error("tail has", len(tail), "elements")
	}
}
