package sequencer

import (
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestReadNothing(t *testing.T) {
	sequencers, cleanup := Mocks()
	defer cleanup()
	count := countTxns(sequencers[0])
	if count != 0 {
		t.Error(count)
	}
}

func TestReadBatches(t *testing.T) {
	sequencers, cleanup := Mocks()
	defer cleanup()
	go submitTxns(sequencers[0])
	count := countTxns(sequencers[0])
	if count != 300 {
		t.Error(count)
	}
}

func TestPutAndGet(t *testing.T) {
	sequencers, cleanup := Mocks()
	defer cleanup()
	var txnA = txns.Write0a()
	var txnB = txns.Write0e()
	var txnC = txns.Write1b()
	// Submit 3 txns
	sequencers[0].Submit(txnA)
	sequencers[0].Submit(txnB)
	sequencers[0].Submit(txnC)
	// Fetch a batch of transactions from slot 0
	since := int64(0)
	until := (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
	var batch []*txns.Txn
	sequencers[0].Batch(BatchArgs{since, until, 0}, &batch)
	if len(batch) != 2 {
		t.Error(len(batch))
	}
	// Submit 3 new transactions
	sequencers[0].Submit(txnA)
	sequencers[0].Submit(txnB)
	sequencers[0].Submit(txnC)
	// Fetch a batch of transaction from slot 1
	since = until
	until = (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
	sequencers[0].Batch(BatchArgs{since, until, 1}, &batch)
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
	until := timer.EndOfBatch(timer.Next(0))
	for i := 0; i < 100; i++ {
		var batch []*txns.Txn
		slot.Batch(BatchArgs{since, until, 0}, &batch)
		count += len(batch)
		since = until
		until = until + timer.BatchSize.Nanoseconds()
	}
	return count
}

func Mocks() (sequencers [globals.Partitions]Sequencer, cleanup func()) {
	var partitions [globals.Partitions]storage.Storage
	servers, clients, cleanup := mocks.Servers()
	for i := 0; i < globals.Partitions; i++ {
		partitions[i] = storage.NewStorage(i, mocks.RocksDir)
		sequencers[i] = NewSequencer(i, mocks.LogDir, clients)
		servers[i].Register(partitions[i])
	}
	return
}
