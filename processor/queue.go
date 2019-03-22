package processor

import (
	"fmt"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

type pendingTxn struct {
	number             int64
	readSet, writeSet  []transactions.Range
	serialized         []byte
	remoteReads        chan []kvs.Row
	abortedByConflicts chan bool
}

func newPendingTxn(txn sequencer.Transaction) *pendingTxn {
	return &pendingTxn{
		number:             txn.Number,
		readSet:            transactions.ReadSet(txn.Serialized),
		writeSet:           transactions.WriteSet(txn.Serialized),
		serialized:         txn.Serialized,
		remoteReads:        make(chan []kvs.Row),
		abortedByConflicts: make(chan bool),
	}
}

// queue of pending transactions.
// The head of the queue is oldest transaction, which we are currently trying to commit.
// The tail of the queue is the youngest transaction.
type queue struct {
	pending    [timer.MaxPendingTransactions]*pendingTxn
	head, size int
	progress   int64
}

func (q *queue) empty() bool {
	return q.size == 0
}

func (q *queue) full() bool {
	return q.size == timer.MaxPendingTransactions
}

func (q *queue) get(i int) *pendingTxn {
	if i >= q.size {
		panic(fmt.Sprintf("index %d > size %d", i, q.size))
	}
	i = (q.head + i) % timer.MaxPendingTransactions
	return q.pending[i]
}

func (q *queue) enq(txn *pendingTxn) {
	if q.full() {
		panic("pending transaction queue is full")
	}
	tail := (q.head + q.size) % timer.MaxPendingTransactions
	q.pending[tail] = txn
	q.size++
}

func (q *queue) deq() *pendingTxn {
	if q.empty() {
		panic("pending transaction queue is empty")
	}
	evicted := q.pending[q.head]
	q.head = (q.head + 1) % timer.MaxPendingTransactions
	q.size--
	return evicted
}

// wait until txn has completed
func (q *queue) wait(txn int64) {
	for q.progress < txn {
		time.Sleep(time.Duration(txn - q.progress))
	}
}
