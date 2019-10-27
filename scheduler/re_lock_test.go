package scheduler

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestReLock(t *testing.T) {
	var counter int32
	lock := newReLock()
	grabLock := func(txn int64) {
		lock.Lock(txn)
		atomic.AddInt32(&counter, 1)
		if lock.owner != txn {
			t.Error(lock.owner)
		}
		lock.Unlock()
	}
	for txn := 0; txn < 100; txn++ {
		for thread := 0; thread < 10; thread++ {
			go grabLock(int64(txn))
		}
	}
	time.Sleep(1 * time.Second)
	if counter != 1000 {
		t.Error(counter)
	}
}
