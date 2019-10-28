package scheduler

import (
	"fmt"
)

type queue struct {
	list []*pendingTxn
	// Number of elements in the queue
	count int
}

func makeQueue(maxPendingTxns int) *queue {
	return &queue{
		list: make([]*pendingTxn, maxPendingTxns),
	}
}

func (q *queue) empty() bool {
	return q.count == 0
}

func (q *queue) full() bool {
	return q.count == len(q.list)
}

func (q *queue) enq(txn *pendingTxn) {
	if q.full() {
		panic("queue is full")
	}
	q.list[q.count] = txn
	q.count++
}

func (q *queue) peek() *pendingTxn {
	if q.empty() {
		panic("queue is empty")
	}
	return q.list[0]
}

func (q *queue) remove(txn *pendingTxn) {
	i := 0
	for i < q.count {
		if q.list[i] == txn {
			q.list[i] = nil
			break
		} else {
			i++
		}
	}
	if i == q.count {
		panic(fmt.Sprint("did not find", txn.txn.Number, "in queue"))
	}
	for i < q.count-1 {
		q.list[i] = q.list[i+1]
		i++
	}
	q.list[q.count-1] = nil
	q.count--
}
