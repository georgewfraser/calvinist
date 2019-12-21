package locks

import "github.com/georgewfraser/calvinist/txns"

const tableSize = 1 << 20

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
	key  txns.Key
	mode Mode
	x    *txns.Txn
}

func (r *request) contains(key txns.Key, x *txns.Txn) bool {
	return r.key.Equal(key) && r.x.Number == x.Number
}

type lockTable [tableSize]*request

func (t *lockTable) get(key txns.Key) []*request {
	// Find first slot that contains a request on key
	i := key.Hash() % tableSize
	for t[i] != nil && !t[i].key.Equal(key) {
		i = (i + 1) % tableSize
	}
	// Find next slot that doesn't contain a request on key
	j := i
	for t[j] != nil && t[j].key.Equal(key) {
		j = (j + 1) % tableSize
	}
	return t[i:j]
}

func (t *lockTable) remove(key txns.Key, x *txns.Txn) {
	// Find slot we want to remove
	i := key.Hash() % tableSize
	for t[i] != nil && !t[i].contains(key, x) {
		i = (i + 1) % tableSize
	}
	for t[i] != nil {
		t[i] = t[i+1]
		i = (i + 1) % tableSize
	}
}

func (t *lockTable) add(key txns.Key, x *txns.Txn, mode Mode) {
	// Find first slot that contains a request on key
	i := key.Hash() % tableSize
	for t[i] != nil && !t[i].key.Equal(key) {
		i = (i + 1) % tableSize
	}
	// Find next slot that doesn't contain a request on key
	for t[i] != nil && t[i].key.Equal(key) {
		i = (i + 1) % tableSize
	}
	// Evict one element
	evicted := t[i]
	t[i] = &request{key, mode, x}
	// Shift right
	for evicted != nil {
		i = (i + 1) % tableSize
		evicted, t[i] = t[i], evicted
	}
}

func (t *lockTable) status(key txns.Key) Mode {
	// Find first slot that contains a request on key
	i := key.Hash() % tableSize
	for t[i] != nil && !t[i].key.Equal(key) {
		i = (i + 1) % tableSize
	}
	if t[i] == nil {
		return Unlocked
	}
	return t[i].mode
}
