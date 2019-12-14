package sequencer

import "github.com/georgewfraser/hobbes/txns"

// Sequencer provides a GoRPC-compatible wrapper around Local.
type Sequencer struct {
	local Local
}

// Submit a single transaction for execution.
func (s Sequencer) Submit(x *txns.Txn, reply *txns.Txn) error {
	s.local.Submit(x)
	*reply = *x
	return nil
}

// Batch holds the arguments to Sequencer.Batch
type Batch struct {
	Since, Until int64
	Partition    int
}

// Batch of recent transactions writing a specific partition.
func (s Sequencer) Batch(args Batch, reply *[]*txns.Txn) error {
	*reply = s.local.Batch(args.Since, args.Until, args.Partition)
	return nil
}
