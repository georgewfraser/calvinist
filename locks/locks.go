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

func (m *Manager) acquireReadLocks(x *txns.Txn) int {
	notAcquired := 0
	remoteReads := x.ActiveParticipants()
	for _, k := range x.ReadSet {
		// Acquire 1 read lock which will be held until the end of the transaction, plus 1 read lock for every remote read.
		// Every time a remote partition completes a read, it releases 1 read lock.
		// When the transaction finishes, it will release the final read lock.
		notAcquired += m.acquireReadLock(k, x, remoteReads+1)
	}
	for _, k := range x.ReadWriteSet {
		// Acquire 1 read lock for every remote read.
		// Every time a remote partition completes a read, it releases 1 read lock.
		// Once all the read locks have been released, the transaction will acquire a write lock and begin executing.
		// When the transaction finishes, it will release the write lock.
		notAcquired += m.acquireReadLock(k, x, remoteReads)
	}
	return notAcquired
}

func (m *Manager) acquireReadLock(k txns.Key, x *txns.Txn, n int) int {
	notAcquired := 0
	if k.Partition() == m.partition {
		requests := m.locks.get(k)
		if containsWrite(requests) {
			notAcquired++
		}
		for i := 0; i < n; i++ {
			m.locks.add(k, x, Read)
		}
	}
	return notAcquired
}

func (m *Manager) acquireWriteLocks(x *txns.Txn) int {
	notAcquired := 0
	for _, k := range x.ReadWriteSet {
		// Acquire 1 write lock for every key in the write set.
		// The transaction will initially be blocked by its own read locks until all remote reads are served.
		// Then, the write lock will be held until the transaction is complete.
		notAcquired += m.acquireWriteLock(k, x)
	}
	for _, k := range x.WriteSet {
		// Acquire 1 write lock for every key in the write set.
		notAcquired += m.acquireWriteLock(k, x)
	}
	return notAcquired
}

func (m *Manager) acquireWriteLock(k txns.Key, x *txns.Txn) int {
	notAcquired := 0
	if k.Partition() == m.partition {
		if m.locks.status(k) != Unlocked {
			notAcquired++
		}
		m.locks.add(k, x, Write)
	}
	return notAcquired
}

// ReleaseReadLock releases a read lock held by a remote partition for the purpose of serving remote reads.
// For simplicity, we use the same mechanism for serving local reads.
func (m *Manager) ReleaseReadLock(k txns.Key, x int64) {
	m.latch.Lock()
	defer m.latch.Unlock()
	m.releaseKey(x, k)
}

// Release releases all locks held by the local partition for the purpose of isolation.
func (m *Manager) Release(x *txns.Txn) {
	m.latch.Lock()
	defer m.latch.Unlock()
	for _, k := range x.ReadSet {
		m.releaseKey(x.Number, k)
	}
	for _, k := range x.ReadWriteSet {
		m.releaseKey(x.Number, k)
	}
	for _, k := range x.WriteSet {
		m.releaseKey(x.Number, k)
	}
}

func (m *Manager) releaseKey(x int64, k txns.Key) {
	if k.Partition() != m.partition {
		return
	}
	requests := m.locks.get(k)
	firstRequest := true
	firstWriteRequest := true
	i := 0
	for requests[i].x.Number != x {
		firstRequest = false
		if requests[i].mode == Write {
			firstWriteRequest = false
		}
		i++
	}
	m.releaseLock(requests[i:], firstRequest, firstWriteRequest)
	m.locks.remove(k, x)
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
