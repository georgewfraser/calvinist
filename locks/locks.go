package locks

import (
	"github.com/georgewfraser/calvinist/txns"
)

// TODO make this a map
const tableSize = 100

// Mode can be Read, Write, or Unlocked.
type Mode int

const (
	// Unlocked means there are no locks on this key.
	Unlocked Mode = iota
	// Read means a running transaction reads this key.
	Read
	// Write means a running transaction writes this key.
	Write
)

type request struct {
	x    *txns.Txn
	mode Mode
	next *request
}

type bucket struct {
	key      txns.Key
	requests *request
	next     *bucket
}

func (b *bucket) empty() bool {
	return b.requests == nil
}

func (b *bucket) containsWrite() bool {
	for tail := b.requests; tail != nil; tail = tail.next {
		if tail.mode == Write {
			return true
		}
	}
	return false
}

func (b *bucket) add(x *txns.Txn, mode Mode) {
	if b.requests == nil {
		b.requests = &request{
			x:    x,
			mode: mode,
		}
		return
	}
	tail := b.requests
	for tail.next != nil {
		tail = tail.next
	}
	tail.next = &request{
		x:    x,
		mode: mode,
	}
}

func (b *bucket) remove(x *txns.Txn) {
	if b.requests.x.Number == x.Number {
		b.requests = b.requests.next
		return
	}
	tail := b.requests
	for tail.x.Number != x.Number {
		tail = tail.next
	}
	tail.next = tail.next.next
}

// Manager tracks all the locks on a single partition.
type Manager struct {
	partition int
	lockTable [tableSize]*bucket
	ready     []*txns.Txn
	waiting   map[int64]int
}

// get the list of requests waiting on key.
func (m *Manager) get(key txns.Key) *bucket {
	hash := key.Hash() % tableSize
	for next := m.lockTable[hash]; next != nil; next = next.next {
		if next.key.Equal(key) {
			return next
		}
	}
	var requests bucket
	requests.key = key
	requests.next = m.lockTable[hash]
	m.lockTable[hash] = &requests
	return &requests
}

// remove all requests waiting on key.
func (m *Manager) remove(key txns.Key) {
	hash := key.Hash() % tableSize
	bucket := m.lockTable[hash]
	if bucket.key.Equal(key) {
		m.lockTable[hash] = bucket.next
	}
	for !bucket.next.key.Equal(key) {
		bucket = bucket.next
	}
	bucket.next = bucket.next.next
}

// NewManager creates a new lock manager.
func NewManager(partition int) *Manager {
	var manager Manager
	manager.partition = partition
	manager.waiting = make(map[int64]int)
	return &manager
}

func (m *Manager) Status(key txns.Key) Mode {
	hash := key.Hash() % tableSize
	for next := m.lockTable[hash]; next != nil; next = next.next {
		if next.key.Equal(key) {
			return next.requests.mode
		}
	}
	return Unlocked
}

// Lock all keys associated with a transaction before we run it.
func (m *Manager) Lock(x *txns.Txn) bool {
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
			requests := m.get(key)
			if !requests.empty() {
				notAcquired++
			}
			requests.add(x, Write)
		}
	}
	return notAcquired
}

func (m *Manager) acquireReadLocks(x *txns.Txn) int {
	notAcquired := 0
	for _, key := range x.ReadSet {
		if key.Partition() == m.partition {
			requests := m.get(key)
			if requests.containsWrite() {
				notAcquired++
			}
			requests.add(x, Read)
		}
	}
	return notAcquired
}

// Release all locks held by a transaction.
func (m *Manager) Release(x *txns.Txn) {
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
	requests := m.get(key)
	firstRequest := true
	firstWriteRequest := true
	target := requests.requests
	for target != nil && target.x.Number != x.Number {
		firstRequest = false
		if target.mode == Write {
			firstWriteRequest = false
		}
		target = target.next
	}
	m.releaseLock(target, firstRequest, firstWriteRequest)
	requests.remove(x)
	if requests.empty() {
		m.remove(key)
	}
}

func (m *Manager) releaseLock(target *request, firstRequest, firstWriteRequest bool) {
	if target.next == nil {
		return
	}
	// If the released request:
	//  (1) Held a write lock.
	//  (2) Held a read lock alone.
	//  (3) Was the first write request following a series of read requests, followed by a read request.
	// then grant subsequent requests.
	holdsLock := firstRequest && target.mode == Write ||
		firstRequest && target.mode == Read && target.next.mode == Write ||
		firstWriteRequest && target.mode == Write && target.next.mode == Read
	if holdsLock {
		if target.next.mode == Write {
			m.releaseWrite(target.next)
		} else if target.next.mode == Read {
			m.releaseReads(target.next)
		}
	}
}

func (m *Manager) releaseReads(target *request) {
	for target != nil && target.mode == Read {
		m.unblockTxn(target.x)
		target = target.next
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
