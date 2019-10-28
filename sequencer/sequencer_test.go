package sequencer

import (
	"strconv"
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestPutAndGet(t *testing.T) {
	LaunchEmbeddedEtcd()
	var txnA = txns.Write0a
	var txnB = txns.Write0e
	var txnC = txns.Write1b
	slots := Connect(config.Default)
	// Submit 3 txns
	slots[0].Submit(txnA)
	slots[0].Submit(txnB)
	finish := slots[0].Submit(txnC)
	// Fetch a batch of transactions from slot 0
	until := (finish/timer.BatchSizeNs + 1) * timer.BatchSizeNs
	batch := slots[0].Batch(until, 0)
	if len(batch) != 2 {
		t.Errorf("expected 3 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	slots[0].Submit(txnA)
	slots[0].Submit(txnB)
	finish = slots[0].Submit(txnC)
	// Fetch a batch of transaction from slot 1
	until = (finish/timer.BatchSizeNs + 1) * timer.BatchSizeNs
	batch = slots[0].Batch(until, 1)
	if len(batch) != 1 {
		t.Errorf("expected 1 transactions but got %d", len(batch))
	}
}

func submitTxns(t *testing.T, slot *Slot) {
	for i := 0; i < 100; i++ {
		slot.Submit(txns.Write0a)
		slot.Submit(txns.Write0e)
		slot.Submit(txns.Write0i)
		time.Sleep(1 * 1000 * 1000)
	}
}

func sliceTxns(t *testing.T, slot *Slot, expect int) {
	count := 0
	for i := 0; i < 100; i++ {
		// Find the edge of the next batch of transactions
		until := (slot.counter.Peek()/timer.BatchSizeNs + 1) * timer.BatchSizeNs
		// Fetch a batch of transactions
		batch := slot.Batch(until, 0)
		join := make([]string, len(batch))
		for i, txn := range batch {
			join[i] = strconv.FormatInt(txn.Number, 10)
		}
		count += len(batch)
	}
	if count < expect {
		t.Error("counted", count, "txns < ", expect)
	}
}

func TestReadNothing(t *testing.T) {
	LaunchEmbeddedEtcd()
	slots := Connect(config.Default)
	sliceTxns(t, slots[0], 0)
}

func TestReadBatches(t *testing.T) {
	LaunchEmbeddedEtcd()
	slots := Connect(config.Default)
	go submitTxns(t, slots[0])
	sliceTxns(t, slots[0], 300)
}

func TestManyClients(t *testing.T) {
	LaunchEmbeddedEtcd()
	slots := Connect(config.Default)
	for i := 0; i < 5; i++ {
		go submitTxns(t, slots[0])
	}
	sliceTxns(t, slots[0], 300*5)
}
