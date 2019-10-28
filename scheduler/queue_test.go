package scheduler

import (
	"testing"
)

func TestFull(t *testing.T) {
	var q queue
	txns := examples()
	for _, t := range txns {
		q.enq(t)
	}
	if !q.full() {
		t.Error("not full")
	}
	q.remove(txns[0])
	if q.full() {
		t.Error("still full")
	}
	q.enq(txns[0])
	if !q.full() {
		t.Error("not full")
	}
}

func TestRemoveFirst(t *testing.T) {
	var q queue
	var txn pendingTxn
	txn.txn.Number = 1
	q.enq(&txn)
	q.remove(&txn)
	if !q.empty() {
		t.Error("not empty")
	}
}

func examples() [maxConcurrency]*pendingTxn {
	var examples [maxConcurrency]*pendingTxn
	for i := 0; i < maxConcurrency; i++ {
		var txn pendingTxn
		txn.txn.Number = int64(i)
		examples[i] = &txn
	}
	return examples
}
