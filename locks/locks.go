package locks

import (
	"sync"

	"github.com/georgewfraser/calvinist/txns"
)

// Manager tracks all the locks on a single partition.
type Manager struct {
	partition int
	latch     sync.Mutex
	locks     lockTable
	ready     []*txns.Txn
	waiting   map[int64]int
}

// NewManager creates a new lock manager.
func NewManager(partition int) *Manager {
	var manager Manager
	manager.partition = partition
	manager.waiting = make(map[int64]int)
	return &manager
}

// Status tells us what lock is currently held on key.
func (m *Manager) Status(key txns.Key) Mode {
	m.latch.Lock()
	defer m.latch.Unlock()
	return m.locks.status(key)
}

// Lock all keys associated with a transaction before we run it.
func (m *Manager) Lock(x *txns.Txn) bool {
	m.latch.Lock()
	defer m.latch.Unlock()
	notAcquired := m.acquireReadLocks(x) + m.acquireWriteLocks(x)
	if notAcquired > 0 {
		m.waiting[x.Number] = notAcquired
	} else {
		m.ready = append(m.ready, x)
	}
	return notAcquired == 0
}

func (m *Manager) acquireWriteLocks(x *txns.Txn) int {
	notAcquired := 0
	for _, key := range x.WriteSet {
		if key.Partition() == m.partition {
			if m.locks.status(key) != Unlocked {
				notAcquired++
			}
			m.locks.add(key, x, Write)
		}
	}
	return notAcquired
}

func (m *Manager) acquireReadLocks(x *txns.Txn) int {
	notAcquired := 0
	for _, key := range x.ReadSet {
		if key.Partition() == m.partition {
			requests := m.locks.get(key)
			if containsWrite(requests) {
				notAcquired++
			}
			m.locks.add(key, x, Read)
		}
	}
	return notAcquired
}

// Release all locks held by a transaction.
func (m *Manager) Release(x *txns.Txn) {
	m.latch.Lock()
	defer m.latch.Unlock()
	for _, key := range x.ReadSet {
		m.releaseKey(key, x)
	}
	for _, key := range x.WriteSet {
		m.releaseKey(key, x)
	}
}

func (m *Manager) releaseKey(key txns.Key, x *txns.Txn) {
	if key.Partition() != m.partition {
		return
	}
	requests := m.locks.get(key)
	firstRequest := true
	firstWriteRequest := true
	i := 0
	for requests[i].x.Number != x.Number {
		firstRequest = false
		if requests[i].mode == Write {
			firstWriteRequest = false
		}
		i++
	}
	m.releaseLock(requests[i:], firstRequest, firstWriteRequest)
	m.locks.remove(key, x)
}

func (m *Manager) releaseLock(target []*request, firstRequest, firstWriteRequest bool) {
	if len(target) == 1 {
		return
	}
	// If the released request:
	//  (1) Held a write lock.
	//  (2) Held a read lock alone.
	//  (3) Was the first write request following a series of read requests, followed by a read request.
	// then grant subsequent requests.
	holdsLock := firstRequest && target[0].mode == Write ||
		firstRequest && target[0].mode == Read && target[1].mode == Write ||
		firstWriteRequest && target[0].mode == Write && target[1].mode == Read
	if holdsLock {
		if target[1].mode == Write {
			m.releaseWrite(target[1])
		} else if target[1].mode == Read {
			m.releaseReads(target[1:])
		}
	}
}

func (m *Manager) releaseReads(target []*request) {
	for i := 0; i < len(target) && target[i].mode == Read; i++ {
		m.unblockTxn(target[i].x)
	}
}

func (m *Manager) releaseWrite(target *request) {
	m.unblockTxn(target.x)
}

func (m *Manager) unblockTxn(x *txns.Txn) {
	newCount := m.waiting[x.Number] - 1
	m.waiting[x.Number] = newCount
	if newCount == 0 {
		m.ready = append(m.ready, x)
		delete(m.waiting, x.Number)
	}
}

func containsWrite(requests []*request) bool {
	for _, r := range requests {
		if r.mode == Write {
			return true
		}
	}
	return false
}
