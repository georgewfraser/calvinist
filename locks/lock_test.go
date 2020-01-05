package locks

import (
	"reflect"
	"testing"

	"github.com/georgewfraser/calvinist/txns"
)

func TestSimpleLocking(t *testing.T) {
	lm := NewManager(0)

	x1 := txns.MockTxn("a", "")
	x2 := txns.MockTxn("", "a")
	x3 := txns.MockTxn("a", "")
	a := key("a")

	// Txn 1 acquires read lock.
	if !lm.Lock(x1) {
		t.Fatal("did not acquire a")
	}
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}

	// Txn 2 requests write lock. Not granted.
	if lm.Lock(x2) {
		t.Fatal("acquired a")
	}
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}

	// Txn 3 requests read lock. Not granted.
	if lm.Lock(x3) {
		t.Fatal("acquired a")
	}
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}

	// Txn 1 releases lock.  Txn 2 is granted write lock.
	releaseRemoteReadLocks(lm, x1)
	lm.Release(x1)
	if lm.Status(a) != Write {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 2 {
		t.Fatal(len(lm.ready))
	}

	// Txn 2 releases lock.  Txn 3 is granted read lock.
	releaseRemoteReadLocks(lm, x2)
	lm.Release(x2)
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 3 {
		t.Fatal(len(lm.ready))
	}
}

func TestOutOfOrderLocking(t *testing.T) {
	lm := NewManager(0)

	x1 := txns.MockTxn("a", "")
	x2 := txns.MockTxn("", "a")
	x3 := txns.MockTxn("a", "")
	x4 := txns.MockTxn("a", "")
	a := key("a")

	lm.Lock(x1) // Txn 1 acquires read lock.
	lm.Lock(x2) // Txn 2 requests write lock. Not granted.
	lm.Lock(x3) // Txn 3 requests read lock. Not granted.
	lm.Lock(x4) // Txn 4 requests read lock. Not granted.

	// Txn 1 should now have a read lock.
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 1 {
		t.Fatal(len(lm.ready))
	}

	// Txn 2 cancels write lock request.
	lm.Release(x2)

	// Txns 1, 3 and 4 should now have a shared lock.
	if lm.Status(a) != Read {
		t.Fatal(lm.Status(a))
	}
	if len(lm.ready) != 3 {
		t.Fatal(len(lm.ready))
	}
	if !reflect.DeepEqual(lm.ready, []*txns.Txn{x1, x3, x4}) {
		t.Fatal(lm.ready)
	}
}

func releaseRemoteReadLocks(lm *Manager, x *txns.Txn) {
	remoteReads := x.ActiveParticipants()
	for _, k := range x.ReadSet {
		for i := 0; i < remoteReads; i++ {
			lm.ReleaseReadLock(k, x.Number)
		}
	}
	for _, k := range x.ReadWriteSet {
		for i := 0; i < remoteReads; i++ {
			lm.ReleaseReadLock(k, x.Number)
		}
	}
}
