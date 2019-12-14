package sequencer

import (
	"net/rpc"

	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
	"github.com/georgewfraser/hobbes/xlog"
)

// Local is a single sequencer that writes one partition of the transaction log.
type Local struct {
	counter   *timer.Timer
	log       *xlog.Log
	global    storage.Global
	prevBatch struct {
		since, until int64
		xs           []*txns.Txn
	}
}

// NewLocal creates a new local sequencer.
func NewLocal(partition int, dir string, global storage.Global, server *rpc.Server) Local {
	var s Local
	s.counter = timer.New(partition)
	s.log = xlog.Open(dir)
	s.global = global
	server.Register(Sequencer{s})
	return s
}

// Submit a single transaction for execution.
func (s Local) Submit(x *txns.Txn) {
	x.Number = s.counter.Tick()
	s.log.Append(x)
}

// Batch of recent transactions writing a specific partition.
func (s Local) Batch(since, until int64, partition int) []*txns.Txn {
	s.counter.Wait(until)
	xs := s.getOrUpdatePrevBatch(since, until)
	return filterWritesPartition(xs, partition)
}

func (s Local) getOrUpdatePrevBatch(since, until int64) []*txns.Txn {
	if s.prevBatch.since != since || s.prevBatch.until != until {
		s.prevBatch.xs = s.log.Scan(since, until)
		s.prevBatch.since = since
		s.prevBatch.until = until
		for _, x := range s.prevBatch.xs {
			x.Analyze(s.global)
		}
	}
	return s.prevBatch.xs
}

func filterWritesPartition(xs []*txns.Txn, partition int) []*txns.Txn {
	var filter []*txns.Txn
	for _, x := range xs {
		if writesPartition(x, partition) {
			filter = append(filter, x)
		}
	}
	return filter
}

func writesPartition(x *txns.Txn, partition int) bool {
	for _, key := range x.WriteSet {
		if key.Partition() == partition {
			return true
		}
	}
	return false
}
