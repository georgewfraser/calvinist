package sequencer

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Azure/golua/lua"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestPutAndGet(t *testing.T) {
	checkpoint := timer.Now(0)
	var txnA = txns.New(txns.ReadWriteAB)
	var txnB = txns.New(txns.ReadWriteBC)
	var txnC = txns.New(txns.ReadWriteCD)
	slot := Connect(mocks.Kvs(), 1, checkpoint)
	// Submit 3 txns
	start := slot.Submit(txnA).Number
	slot.Submit(txnB)
	finish := slot.Submit(txnC).Number
	// Fetch a batch of transactions, excluding keyspace c
	batch := slot.Slice(start, finish+timer.MaxSlots, lua.String("a"), lua.String("c"))
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	start = slot.Submit(txnA).Number
	slot.Submit(txnB)
	finish = slot.Submit(txnC).Number
	// Fetch a batch of transactions, including keyspace c
	batch = slot.Slice(start, finish+timer.MaxSlots, lua.String("a"), lua.String("d"))
	if len(batch) != 3 {
		t.Errorf("expected 3 ttransactionsxns but got %d", len(batch))
	}
}

func submitTxns(t *testing.T, slot *Slot) {
	for i := 0; i < 100; i++ {
		a := slot.Submit(txns.New(txns.ReadWriteAB))
		b := slot.Submit(txns.New(txns.ReadWriteBC))
		c := slot.Submit(txns.New(txns.ReadWriteCD))
		t.Log("submit\t", a.Number, b.Number, c.Number)
		time.Sleep(1 * 1000 * 1000)
	}
}

func sliceTxns(t *testing.T, slot *Slot, checkpoint int64, expect int) {
	count := 0
	since := checkpoint
	batchSize := int64(1 * 1000 * 1000)
	for i := 0; i < 200; i++ {
		until := since + batchSize
		batch := slot.Slice(since, until, lua.String("a"), lua.String("d"))
		join := make([]string, len(batch))
		for i, txn := range batch {
			join[i] = strconv.FormatInt(txn.Number, 10)
		}
		t.Log("slice\t", since, "-", until, strings.Join(join, ", "))
		count += len(batch)
		since = until
		t.Log("total\t", count)
	}
	if count < expect {
		t.Error("counted", count, "txns")
	}
}

func TestReadBatches(t *testing.T) {
	checkpoint := timer.Now(0) / 1000000 * 1000000
	slot := Connect(mocks.Kvs(), 1, checkpoint)
	go submitTxns(t, slot)
	sliceTxns(t, slot, checkpoint, 300)
}

func TestManyClients(t *testing.T) {
	checkpoint := timer.Now(0)
	slot := Connect(mocks.Kvs(), 1, checkpoint)
	for i := 0; i < 5; i++ {
		go submitTxns(t, slot)
	}
	sliceTxns(t, slot, checkpoint, 300*5)
}
