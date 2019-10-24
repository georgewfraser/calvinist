package sequencer

import (
	"strconv"
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestPutAndGet(t *testing.T) {
	LaunchEmbeddedEtcd()
	checkpoint := timer.Now(0)
	var txnA = txns.ReadWriteAB
	var txnB = txns.ReadWriteBC
	var txnC = txns.ReadWriteCD
	slot := Connect(1, checkpoint)
	// Submit 3 txns
	slot.Submit(txnA)
	slot.Submit(txnB)
	finish := slot.Submit(txnC)
	// Fetch a batch of transactions, excluding keyspace c
	until := (finish/timer.BatchSizeNs+1)*timer.BatchSizeNs + int64(slot.slot)
	batch := slot.Slice(until, []byte("a"), []byte("c"))
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	slot.Submit(txnA)
	slot.Submit(txnB)
	finish = slot.Submit(txnC)
	// Fetch a batch of transactions, including keyspace c
	until = (finish/timer.BatchSizeNs+1)*timer.BatchSizeNs + int64(slot.slot)
	batch = slot.Slice(until, []byte("a"), []byte("d"))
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

func sliceTxns(t *testing.T, slot *Slot, checkpoint int64, expect int) {
	count := 0
	for i := 0; i < 100; i++ {
		// Find the edge of the next batch of transactions
		until := (slot.counter.Peek()/timer.BatchSizeNs+1)*timer.BatchSizeNs + int64(slot.slot)
		// Fetch a batch of transactions
		batch := slot.Slice(until, []byte("a"), []byte("d"))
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
	checkpoint := timer.Now(0) / 1000000 * 1000000
	slot := Connect(1, checkpoint)
	sliceTxns(t, slot, checkpoint, 0)
}

func TestReadBatches(t *testing.T) {
	LaunchEmbeddedEtcd()
	checkpoint := timer.Now(0) / 1000000 * 1000000
	slot := Connect(1, checkpoint)
	go submitTxns(t, slot)
	sliceTxns(t, slot, checkpoint, 300)
}

func TestManyClients(t *testing.T) {
	LaunchEmbeddedEtcd()
	checkpoint := timer.Now(0)
	slot := Connect(1, checkpoint)
	for i := 0; i < 5; i++ {
		go submitTxns(t, slot)
	}
	sliceTxns(t, slot, checkpoint, 300*5)
}
