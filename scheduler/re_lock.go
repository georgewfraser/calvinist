package scheduler

import "sync"

type reLock struct {
	owner int64
	count int
	latch *sync.Mutex
	wait  *sync.Cond
}

func newReLock() *reLock {
	var latch sync.Mutex
	wait := sync.NewCond(&latch)
	return &reLock{
		latch: &latch,
		wait:  wait,
	}
}

func (lock *reLock) Lock(txn int64) {
	lock.latch.Lock()
	for !lock.tryLock(txn) {
		lock.wait.Wait()
	}
	lock.latch.Unlock()
}

func (lock *reLock) tryLock(txn int64) bool {
	if lock.count == 0 {
		lock.owner = txn
		lock.count = 1
		return true
	}
	if lock.owner == txn {
		lock.count++
		return true
	}
	return false
}

func (lock *reLock) Unlock() bool {
	lock.latch.Lock()
	lock.count--
	if lock.count == 0 {
		lock.wait.Broadcast()
	}
	unlocked := lock.count == 0
	lock.latch.Unlock()
	return unlocked
}
