package scheduler

import "github.com/georgewfraser/hobbes/storage"

// TODO it would be better to store locks inline with values for cache locality
type lockManager map[string]*reLock

func (locks lockManager) Lock(key storage.Key, txn int64) {
	keyS := string(key.Prefix())
	if lock, ok := locks[keyS]; ok {
		lock.Lock(txn)
	} else {
		locks[keyS] = newReLock()
	}
}

func (locks lockManager) Unlock(key storage.Key, txn int64) {
	keyS := string(key.Prefix())
	val := locks[keyS]
	val.Unlock()
	// NOTE locks are never removed, this won't work in real datasets
}
