package sequencer

import (
	"log"
	"net/rpc"
	"strconv"

	"github.com/georgewfraser/hobbes/txns"
)

// Remote wraps an RPC connection to a remote partition.
type Remote struct {
	client *rpc.Client
}

// NewRemote connects to a remote partition via RPC.
func NewRemote(host string, port int) Remote {
	rpc, err := rpc.Dial("tcp", host+":"+strconv.Itoa(port))
	if err != nil {
		log.Fatal("dialing:", err)
	}
	return Remote{rpc}
}

// Submit a single transaction for execution.
func (s Remote) Submit(x *txns.Txn) {
	err := s.client.Call("Sequencer.Submit", x, x)
	if err != nil {
		panic(err)
	}
}

// Batch of recent transactions writing a specific partition.
func (s Remote) Batch(since, until int64, partition int) []*txns.Txn {
	var reply []*txns.Txn
	err := s.client.Call("Sequencer.Batch", Batch{since, until, partition}, &reply)
	if err != nil {
		panic(err)
	}
	return reply
}
