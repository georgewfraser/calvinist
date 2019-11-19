package sequencer

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

type testDB struct {
	slots [globals.Partitions]*Local
}

func withTestDB(test func(db testDB)) {
	os.RemoveAll("../.rocksdb")
	os.RemoveAll("../.xlog")
	var db testDB
	defer os.RemoveAll("../.rocksdb")
	// Create globals.Partitions dbs
	var locals [globals.Partitions]storage.Local
	for i := range locals {
		listener, server := mocks.RpcServer(globals.DefaultPort + i)
		defer listener.Close()
		dir := fmt.Sprintf("../.rocksdb/%03d", i)
		locals[i] = storage.NewLocal(i, dir, server)
		defer locals[i].Close()
	}
	// Create a global view
	var parts [globals.Partitions]txns.Reader
	for i := range parts {
		if i == 0 {
			parts[i] = locals[i]
		} else {
			remote := storage.NewRemote("localhost", globals.DefaultPort+i)
			defer remote.Close()
			parts[i] = remote
		}
	}
	global := storage.NewGlobal(parts[:])
	// Create sequencers
	defer os.RemoveAll("../.xlog")
	var slots [globals.Partitions]*Local
	for i := range slots {
		dir := fmt.Sprintf("../.xlog/%03d", i)
		db.slots[i] = NewLocal(i, dir, global)
	}
	test(db)
}

func TestReadNothing(t *testing.T) {
	withTestDB(func(db testDB) {
		count := countTxns(db.slots[0])
		if count != 0 {
			t.Error(count)
		}
	})
}

func TestReadBatches(t *testing.T) {
	withTestDB(func(db testDB) {
		go submitTxns(db.slots[0])
		count := countTxns(db.slots[0])
		if count != 300 {
			t.Error(count)
		}
	})
}

func TestPutAndGet(t *testing.T) {
	withTestDB(func(db testDB) {
		var txnA = txns.Write0a()
		var txnB = txns.Write0e()
		var txnC = txns.Write1b()
		// Submit 3 txns
		db.slots[0].Submit(txnA)
		db.slots[0].Submit(txnB)
		db.slots[0].Submit(txnC)
		// Fetch a batch of transactions from slot 0
		since := int64(0)
		until := (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
		batch := db.slots[0].Batch(since, until, 0)
		if len(batch) != 2 {
			t.Error(len(batch))
		}
		// Submit 3 new transactions
		db.slots[0].Submit(txnA)
		db.slots[0].Submit(txnB)
		db.slots[0].Submit(txnC)
		// Fetch a batch of transaction from slot 1
		since = until
		until = (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
		batch = db.slots[0].Batch(since, until, 1)
		if len(batch) != 1 {
			t.Error(len(batch))
		}
	})
}

func submitTxns(slot *Local) {
	for i := 0; i < 100; i++ {
		slot.Submit(txns.Write0a())
		slot.Submit(txns.Write0e())
		slot.Submit(txns.Write0i())
		time.Sleep(timer.BatchSize / 10)
	}
}

func countTxns(slot *Local) int {
	var count int
	since := int64(0)
	until := timer.EndOfBatch(timer.Next(0))
	for i := 0; i < 100; i++ {
		batch := slot.Batch(since, until, 0)
		count += len(batch)
		since = until
		until = until + timer.BatchSize.Nanoseconds()
	}
	return count
}
