package scheduler

import (
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

type pendingTxn struct {
	txn     txns.Txn
	reads   chan []storage.Row
	nReads  int
	blocked bool
}

// Submit one transaction for execution.
// Every partition most execute transactions (or skip them) at the same time.
// You must call runOneTxn() once for each time you call Submit(_).
func (sched *Scheduler) Submit(txn txns.Txn) {
	sched.newTxnRequests <- txn
}

// RunOneTxn executes one transaction to completion,
// either by starting a recently queued transaction,
// or by running a transaction that was initially blocked.
func (sched *Scheduler) RunOneTxn() {
	for {
		if !sched.txnQueue.empty() && sched.txnQueue.peek().blocked {
			txn := sched.txnQueue.peek()
			txn.blocked = false
			sched.execute(txn)
			return
		} else if !sched.txnQueue.full() {
			txn := &pendingTxn{
				txn:   <-sched.newTxnRequests,
				reads: make(chan []storage.Row),
			}
			sched.beginTxn(txn)
			if !txn.blocked {
				sched.execute(txn)
				sched.finishTxn(txn)
			}
			return
		}
	}
}

func (sched *Scheduler) beginTxn(txn *pendingTxn) {
	sched.critical.Lock()
	txn.blocked = false
	// Request read locks
	for _, key := range txn.txn.ReadSet() {
		if !sched.contains(key) {
			continue
		}
		row := storage.Get(sched.store, key)
		row.SharedLocks++
		if row.ExclusiveLocks > 0 {
			txn.blocked = true
		}
		storage.Put(sched.store, row)
	}
	// Request write locks
	for _, key := range txn.txn.WriteSet() {
		if !sched.contains(key) {
			continue
		}
		row := storage.Get(sched.store, key)
		row.ExclusiveLocks++
		if row.ExclusiveLocks > 1 || row.SharedLocks > 0 {
			txn.blocked = true
		}
		storage.Put(sched.store, row)
	}
	sched.txnQueue.enq(txn)
	sched.critical.Unlock()
}

func (sched *Scheduler) finishTxn(txn *pendingTxn) {
	sched.critical.Lock()
	// Release read locks
	for _, key := range txn.txn.ReadSet() {
		if !sched.contains(key) {
			continue
		}
		row := storage.Get(sched.store, key)
		row.SharedLocks--
		storage.Put(sched.store, row)
	}
	// Release write locks
	for _, key := range txn.txn.WriteSet() {
		if !sched.contains(key) {
			continue
		}
		row := storage.Get(sched.store, key)
		row.ExclusiveLocks--
		storage.Put(sched.store, row)
	}
	sched.txnQueue.remove(txn)
	sched.critical.Unlock()
}
