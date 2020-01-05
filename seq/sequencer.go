package seq

import (
	"net/rpc"

	"github.com/georgewfraser/calvinist/globals"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/timer"
	"github.com/georgewfraser/calvinist/txns"
	"github.com/georgewfraser/calvinist/xlog"
)

// Sequencer is a single sequencer that writes one partition of the transaction log.
type Sequencer struct {
	counter    *timer.Timer
	log        *xlog.Log
	partitions [globals.P]*rpc.Client
	prevBatch  struct {
		since, until int64
		xs           []*txns.Txn
	}
}

// NewSequencer creates a new local sequencer.
func NewSequencer(partition int, dir string, partitions [globals.P]*rpc.Client) Sequencer {
	var s Sequencer
	s.counter = timer.New(partition)
	s.log = xlog.Open(dir)
	s.partitions = partitions
	return s
}

// Submit a single transaction for execution.
func (s Sequencer) Submit(x *txns.Txn) {
	x.Number = s.counter.Tick()
	s.log.Append(x)
}

// BatchArgs wraps the arguments to Batch for RPC.
type BatchArgs struct {
	Since, Until int64
	Partition    int
}

// Batch of recent transactions writing a specific partition.
func (s Sequencer) Batch(args BatchArgs, reply *[]*txns.Txn) error {
	s.counter.Wait(args.Until)
	xs := s.getOrUpdatePrevBatch(args.Since, args.Until)
	*reply = filterWritesPartition(xs, args.Partition)
	return nil
}

func (s Sequencer) getOrUpdatePrevBatch(since, until int64) []*txns.Txn {
	if s.prevBatch.since != since || s.prevBatch.until != until {
		s.prevBatch.xs = s.log.Scan(since, until)
		s.prevBatch.since = since
		s.prevBatch.until = until
		for _, x := range s.prevBatch.xs {
			x.Analyze(store.Global(s.partitions))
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
	for _, key := range x.ReadWriteSet {
		if key.Partition() == partition {
			return true
		}
	}
	for _, key := range x.WriteSet {
		if key.Partition() == partition {
			return true
		}
	}
	return false
}
