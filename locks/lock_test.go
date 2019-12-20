package locks

import (
	"github.com/georgewfraser/calvinist/txns"
	"testing"
)

func TestSimpleLocking(t *testing.T) {
	lm := NewManager(0)
	// x1 is granted read lock
	x1 := txns.MockTxn("a", "")
	if !lm.Lock(x1) {
		t.Fatal("did not acquire a")
	}
	if lm.Status(key("a")) != Read {
		t.Fatal(lm.Status(key("a")))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}
	// x2 requests write lock and waits
	x2 := txns.MockTxn("", "a")
	if lm.Lock(x2) {
		t.Fatal("acquired a")
	}
	if lm.Status(key("a")) != Read {
		t.Fatal(lm.Status(key("a")))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}
	// x3 requests read lock and waits
	x3 := txns.MockTxn("a", "")
	if lm.Lock(x3) {
		t.Fatal("acquired a")
	}
	if lm.Status(key("a")) != Read {
		t.Fatal(lm.Status(key("a")))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}
	// x1 releases lock, x2 acquires lock
	lm.Release(x1)
	if lm.Status(key("a")) != Write {
		t.Fatal(lm.Status(key("a")))
	}
	if len(lm.ready) != 2 {
		t.Fatal(len(lm.ready))
	}
	// x2 releases lock, x3 acquires lock
	lm.Release(x2)
	if lm.Status(key("a")) != Read {
		t.Fatal(lm.Status(key("a")))
	}
	if len(lm.ready) != 3 {
		t.Fatal(len(lm.ready))
	}
}

func key(k string) txns.Key {
	return txns.Key{Table: 1, Key: []byte(k)}
}
