package seq

import (
	"net/rpc"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/globals"
	"github.com/georgewfraser/calvinist/mocks"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/timer"
	"github.com/georgewfraser/calvinist/txns"
)

type testNode struct {
	client    *rpc.Client
	storage   store.Storage
	sequencer Sequencer
}

func mockServers() (partitions [globals.P]testNode, cleanup func()) {
	servers, clients, cleanup := mocks.Servers(mocks.SchedPort)
	for i := 0; i < globals.P; i++ {
		partitions[i].client = clients[i]
		partitions[i].storage = store.NewStorage(i, mocks.RocksDir)
		partitions[i].sequencer = NewSequencer(i, mocks.LogDir, clients)
		servers[i].Register(partitions[i].storage)
		servers[i].Register(partitions[i].sequencer)
	}
	return
}

func TestReadNothing(t *testing.T) {
	partitions, cleanup := mockServers()
	defer cleanup()
	count := countTxns(partitions[0].sequencer)
	if count != 0 {
		t.Error(count)
	}
}

func TestReadBatches(t *testing.T) {
	partitions, cleanup := mockServers()
	defer cleanup()
	go submitTxns(partitions[0].sequencer)
	count := countTxns(partitions[0].sequencer)
	if count != 300 {
		t.Error(count)
	}
}

func TestPutAndGet(t *testing.T) {
	partitions, cleanup := mockServers()
	defer cleanup()
	var txnA = txns.Write0a()
	var txnB = txns.Write0e()
	var txnC = txns.Write1b()
	// Submit 3 txns
	partitions[0].sequencer.Submit(txnA)
	partitions[0].sequencer.Submit(txnB)
	partitions[0].sequencer.Submit(txnC)
	// Fetch a batch of transactions from slot 0
	since := int64(0)
	until := (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
	var batch []*txns.Txn
	partitions[0].sequencer.Batch(BatchArgs{since, until, 0}, &batch)
	if len(batch) != 2 {
		t.Error(len(batch))
	}
	// Submit 3 new transactions
	partitions[0].sequencer.Submit(txnA)
	partitions[0].sequencer.Submit(txnB)
	partitions[0].sequencer.Submit(txnC)
	// Fetch a batch of transaction from slot 1
	since = until
	until = (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
	partitions[0].sequencer.Batch(BatchArgs{since, until, 1}, &batch)
	if len(batch) != 1 {
		t.Error(len(batch))
	}
}

func submitTxns(slot Sequencer) {
	for i := 0; i < 100; i++ {
		slot.Submit(txns.Write0a())
		slot.Submit(txns.Write0e())
		slot.Submit(txns.Write0i())
		time.Sleep(timer.BatchSize / 10)
	}
}

func countTxns(slot Sequencer) int {
	var count int
	since := int64(0)
	until := timer.EndOfBatch(timer.NextTxn(0))
	for i := 0; i < 100; i++ {
		var batch []*txns.Txn
		slot.Batch(BatchArgs{since, until, 0}, &batch)
		count += len(batch)
		since = until
		until = until + timer.BatchSize.Nanoseconds()
	}
	return count
}
