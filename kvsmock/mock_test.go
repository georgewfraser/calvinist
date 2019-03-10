package kvsmock

import (
	"bytes"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	store := Mem().Table("test", "table")
	key, value := []byte("foo"), []byte("bar")
	version := store.Put(key, value)
	// Get exact version
	foundValue, foundVersion := store.Get(key, version)
	if !bytes.Equal(value, foundValue) {
		t.Fail()
	}
	if version != foundVersion {
		t.Fail()
	}
	// Get latest version
	foundValue, foundVersion = store.Get(key, version+1)
	if !bytes.Equal(value, foundValue) {
		t.Fail()
	}
	if version != foundVersion {
		t.Fail()
	}
	// Get nonexistant version
	foundValue, foundVersion = store.Get(key, 0)
	if foundValue != nil {
		t.Error("found", string(foundValue), "at version", foundVersion)
	}
	// Delete
	version = store.Delete(key)
	foundValue, foundVersion = store.Get(key, version)
	if foundValue != nil {
		t.Error(string(foundValue), "was not deleted")
	}
}

func TestTail(t *testing.T) {
	store := Mem().Table("test", "table")
	a, b, c := []byte("a"), []byte("b"), []byte("c")
	x, y, z := []byte("x"), []byte("y"), []byte("z")
	store.Put(a, x)
	store.Put(b, y)
	version := store.Put(c, z)
	tail := store.Tail(a, version)
	if len(tail) != 3 {
		t.Error("tail has", len(tail), "elements")
	}
}
