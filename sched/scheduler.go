package sched

import (
	"net/rpc"
	"sort"
	"time"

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
	done       chan completed
	locks      *locks.Manager
	// started tracks the newest transaction that has acquired its locks and started executing.
	// It has a single writer, acquireLocks(), and multiple readers, Get(read, reply).
	// We use started to ensure that we don't perform remote reads until the remote partition
	// has acquired read locks and starting executing the transaction.
	started int64
}

type completed struct {
	x       int64
	aborted bool
}

// NewScheduler creates a new scheduler.
func NewScheduler(partition int, since int64, local store.Storage, partitions [globals.P]*rpc.Client) Scheduler {
	var s Scheduler
	s.partition = partition
	s.local = local
	s.partitions = partitions
	s.todo = make(chan *txns.Txn, globals.C)
	s.done = make(chan completed, globals.C)
	s.locks = locks.NewManager(partition)
	go s.readBatches(since)
	go s.acquireLocks()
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
		since = until
	}
}

func (s Scheduler) readRemoteBatch(since, until int64, i int) []*txns.Txn {
	var part []*txns.Txn
	args := seq.BatchArgs{Since: since, Until: until, Partition: s.partition}
	s.partitions[i].Call("Sequencer.Batch", args, &part)
	return part
}

func (s Scheduler) acquireLocks() {
	for {
		x := <-s.todo
		s.locks.Lock(x)
		s.started = x.Number
		go s.execute(x)
	}
}

// Next blocks until it can return the next completed transaction.
func (s Scheduler) Next() (x int64, aborted bool) {
	next := <-s.done
	return next.x, next.aborted
}

// execute a single transaction that already holds its locks.
func (s Scheduler) execute(x *txns.Txn) {
	receive := s.fetchRemoteReads(x)
	reads := s.collectRemoteReads(x, receive)
	writes, abort := x.Execute(snapshot(reads))
	if !abort {
		s.flushLocalWrites(writes)
	}
	s.locks.Release(x)
	s.done <- completed{x.Number, abort}
}

func (s Scheduler) fetchRemoteReads(x *txns.Txn) chan txns.Row {
	receive := make(chan txns.Row)
	for _, k := range x.ReadSet {
		go s.fetchRemoteRead(x, k, receive)
	}
	return receive
}

func (s Scheduler) fetchRemoteRead(x *txns.Txn, k txns.Key, receive chan txns.Row) {
	var row txns.Row
	s.partitions[k.Partition()].Call("Scheduler.Get", ReadArgs{x.Number, k}, &row)
	receive <- row
}

type ReadArgs struct {
	X int64
	K txns.Key
}

// Get a key at a specific transaction from a remote scehduler.
// For simplicity, we use the same mechanism for local reads as well.
func (s Scheduler) Get(read ReadArgs, reply *txns.Row) error {
	// Wait until the requested transaction has acquired read locks.
	for s.started < read.X {
		time.Sleep(time.Duration(read.X - s.started))
	}
	s.local.Get(read.K, reply)
	s.locks.ReleaseReadLock(read.K, read.X)
	return nil
}

func (s Scheduler) collectRemoteReads(x *txns.Txn, receive chan txns.Row) []txns.Row {
	reads := make([]txns.Row, len(x.ReadSet))
	for i := range x.ReadSet {
		reads[i] = <-receive
	}
	return reads
}

func (s Scheduler) flushLocalWrites(writes []txns.Row) {
	for _, row := range writes {
		if row.Key.Partition() == s.partition {
			s.local.Put(row)
		}
	}
}
