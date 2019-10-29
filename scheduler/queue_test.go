package scheduler

import (
	"testing"

	"github.com/georgewfraser/hobbes/config"
)

func TestFull(t *testing.T) {
	q := makeQueue(config.Default.MaxPendingTxns)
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
	q := makeQueue(config.Default.MaxPendingTxns)
	var txn pendingTxn
	txn.txn.Number = 1
	q.enq(&txn)
	q.remove(&txn)
	if !q.empty() {
		t.Error("not empty")
	}
}

func TestRemoveSecond(t *testing.T) {
	q := makeQueue(config.Default.MaxPendingTxns)
	txns := examples()
	for _, t := range txns {
		q.enq(t)
	}
	q.remove(txns[1])
	if q.full() {
		panic("full")
	}
	q.enq(txns[1])
	if !q.full() {
		t.Error("not full")
	}
}

func examples() []*pendingTxn {
	var examples []*pendingTxn
	for i := 0; i < config.Default.MaxPendingTxns; i++ {
		var txn pendingTxn
		txn.txn.Number = int64(i)
		examples = append(examples, &txn)
	}
	return examples
}
