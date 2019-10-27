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
	var txnA = txns.ReadWriteAB
	var txnB = txns.ReadWriteBC
	var txnC = txns.ReadWriteCD
	slot := Connect(0, config.Default)
	// Submit 3 txns
	slot.Submit(txnA)
	slot.Submit(txnB)
	finish := slot.Submit(txnC)
	// Fetch a batch of transactions, excluding keyspace c
	until := (finish/timer.BatchSizeNs + 1) * timer.BatchSizeNs
	batch := slot.Batch(until, []byte("a"), []byte("c"))
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	slot.Submit(txnA)
	slot.Submit(txnB)
	finish = slot.Submit(txnC)
	// Fetch a batch of transactions, including keyspace c
	until = (finish/timer.BatchSizeNs + 1) * timer.BatchSizeNs
	batch = slot.Batch(until, []byte("a"), []byte("d"))
	if len(batch) != 3 {
		t.Errorf("expected 3 transactions but got %d", len(batch))
	}
}

func submitTxns(t *testing.T, slot *Slot) {
	for i := 0; i < 100; i++ {
		slot.Submit(txns.ReadWriteAB)
		slot.Submit(txns.ReadWriteBC)
		slot.Submit(txns.ReadWriteCD)
		time.Sleep(1 * 1000 * 1000)
	}
}

func sliceTxns(t *testing.T, slot *Slot, expect int) {
	count := 0
	for i := 0; i < 100; i++ {
		// Find the edge of the next batch of transactions
		until := (slot.counter.Peek()/timer.BatchSizeNs + 1) * timer.BatchSizeNs
		// Fetch a batch of transactions
		batch := slot.Batch(until, []byte("a"), []byte("d"))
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
	slot := Connect(0, config.Default)
	sliceTxns(t, slot, 0)
}

func TestReadBatches(t *testing.T) {
	LaunchEmbeddedEtcd()
	slot := Connect(0, config.Default)
	go submitTxns(t, slot)
	sliceTxns(t, slot, 300)
}

func TestManyClients(t *testing.T) {
	LaunchEmbeddedEtcd()
	slot := Connect(0, config.Default)
	for i := 0; i < 5; i++ {
		go submitTxns(t, slot)
	}
	sliceTxns(t, slot, 300*5)
}
