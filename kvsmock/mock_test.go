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
	foundValue, foundVersion := store.Get(key, 1)
	if !bytes.Equal(value, foundValue) {
		t.Fail()
	}
	if foundVersion != 1 {
		t.Fail()
	}
	// Get latest version
	foundValue, foundVersion = store.Get(key, 2)
	if !bytes.Equal(value, foundValue) {
		t.Fail()
	}
	if foundVersion != 1 {
		t.Fail()
	}
	// Get nonexistant version
	foundValue, foundVersion = store.Get(key, 0)
	if foundValue != nil {
		t.Error("found", string(foundValue), "at version", foundVersion)
	}
	// Delete
	store.Delete(key, 2)
	foundValue, foundVersion = store.Get(key, 2)
	if foundValue != nil {
		t.Error(string(foundValue), "was not deleted")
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
