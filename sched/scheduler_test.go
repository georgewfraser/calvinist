package sched

import (
	"net/rpc"
	"testing"

	"github.com/georgewfraser/calvinist/globals"
	"github.com/georgewfraser/calvinist/mocks"
	"github.com/georgewfraser/calvinist/seq"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/txns"
)

type testNode struct {
	client    *rpc.Client
	storage   store.Storage
	sequencer seq.Sequencer
	scheduler Scheduler
}

func mockServers() (partitions [globals.P]testNode, cleanup func()) {
	servers, clients, cleanup := mocks.Servers(mocks.SchedPort)
	for i := 0; i < globals.P; i++ {
		partitions[i].client = clients[i]
		partitions[i].storage = store.NewStorage(i, mocks.RocksDir)
		partitions[i].sequencer = seq.NewSequencer(i, mocks.LogDir, clients)
		partitions[i].scheduler = NewScheduler(i, 0, partitions[i].storage, clients)
		servers[i].Register(partitions[i].storage)
		servers[i].Register(partitions[i].sequencer)
		servers[i].Register(partitions[i].scheduler)
	}
	return
}

func TestScheduler(t *testing.T) {
	partitions, cleanup := mockServers()
	defer cleanup()
	var test txns.Row
	test.Key.Table = 1
	test.Key.Key = []byte("a")
	test.Value = []byte("x")
	partitions[test.Key.Partition()].storage.Put(test)
	x := txns.MockTxn("a", "a")
	partitions[0].sequencer.Submit(x)
	next, abort := partitions[0].scheduler.Execute()
	if next != x.Number {
		t.Error(x, next)
	}
	if <-abort {
		t.Error("aborted")
	}
	var read txns.Row
	partitions[test.Key.Partition()].storage.Get(test.Key, &read)
	if read.Value.String() != "X" {
		t.Error(read.Value.String())
	}
}
