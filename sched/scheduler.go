package sched

import (
	"net/rpc"
	"sort"

	"github.com/georgewfraser/calvinist/globals"
	"github.com/georgewfraser/calvinist/locks"
	"github.com/georgewfraser/calvinist/seq"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/timer"
	"github.com/georgewfraser/calvinist/txns"
)

// Scheduler reads batches from all sequencers, executes them, and writes to local storage.
type Scheduler struct {
	partition  int
	local      store.Storage
	partitions [globals.P]*rpc.Client
	todo       chan *txns.Txn
	locks      *locks.Manager
}

// NewScheduler creates a new scheduler.
func NewScheduler(partition int, since int64, local store.Storage, partitions [globals.P]*rpc.Client) Scheduler {
	var s Scheduler
	s.partition = partition
	s.local = local
	s.partitions = partitions
	s.todo = make(chan *txns.Txn, globals.Concurrency)
	s.locks = locks.NewManager(partition)
	go s.readBatches(since)
	return s
}

func (s Scheduler) readBatches(since int64) {
	for {
		var batch []*txns.Txn
		until := timer.EndOfBatch(timer.Now())
		for i := 0; i < globals.P; i++ {
			part := s.readRemoteBatch(since, until, i)
			batch = append(batch, part...)
		}
		sort.Sort(txnSorter(batch))
		for _, x := range batch {
			s.todo <- x
		}
	}
}

func (s Scheduler) readRemoteBatch(since, until int64, i int) []*txns.Txn {
	var part []*txns.Txn
	args := seq.BatchArgs{Since: since, Until: until, Partition: s.partition}
	s.partitions[i].Call("Sequencer.Batch", args, &part)
	return part
}

// Execute the next transaction. This method is not thread-safe! It should be called repeatedly by a single thread per node.
func (s Scheduler) Execute() {
	x := <-s.todo
	s.locks.Lock(x)
	// TODO read needs to block until locks for x have been acquired
	receive := s.requestRemoteReads(x)
	rows := s.collectRemoteReads(receive, len(x.ReadSet))
	writes, abort := x.Execute(snapshot(rows))
	if !abort {
		s.flushLocalWrites(writes)
	}
	s.locks.Release(x)
}

func (s Scheduler) requestRemoteReads(x *txns.Txn) chan txns.Row {
	receive := make(chan txns.Row)
	for _, k := range x.ReadSet {
		go s.fetchRemoteRead(k, receive)
	}
	return receive
}

func (s Scheduler) fetchRemoteRead(k txns.Key, receive chan txns.Row) {
	var reply txns.Row
	s.partitions[k.Partition()].Call("Storage.Read", k, &reply)
	receive <- reply
}

func (s Scheduler) collectRemoteReads(receive chan txns.Row, n int) []txns.Row {
	rows := make([]txns.Row, n)
	for i := 0; i < n; i++ {
		rows[i] = <-receive
	}
	return rows
}

// TODO we don't need to buffer reads and writes under pessimistic concurrency control, we can just directly
func (s Scheduler) flushLocalWrites(writes []txns.Row) {
	for _, row := range writes {
		if row.Key.Partition() == s.partition {
			s.local.Put(row)
		}
	}
}
