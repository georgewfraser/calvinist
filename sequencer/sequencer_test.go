package sequencer

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/transactions"
)

func k(s string) []byte {
	return []byte(s)
}

func conflicts(ss ...string) []transactions.Range {
	if len(ss)%2 != 0 {
		panic("len(ss) must be even")
	}
	ranges := make([]transactions.Range, len(ss)/2)
	for i := 0; i < len(ss); i += 2 {
		ranges[i/2] = transactions.Range{
			Since: []byte(ss[i]),
			Until: []byte(ss[i+1]),
		}
	}
	return ranges
}

func TestPutAndGet(t *testing.T) {
	checkpoint := timer.Now(0)
	var txnA = transactions.NewMock(
		conflicts("a", "b"),
		conflicts("a", "b"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	var txnB = transactions.NewMock(
		conflicts("b", "c"),
		conflicts("b", "c"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	var txnC = transactions.NewMock(
		conflicts("c", "d"),
		conflicts("c", "d"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	slot := Connect(kvsmock.Mem(), 1, checkpoint)
	// Submit 3 transactions
	start := slot.Submit(txnA).Number
	slot.Submit(txnB)
	finish := slot.Submit(txnC).Number
	// Fetch a batch of transactions, excluding keyspace c
	batch := slot.Slice(start, finish+timer.MaxSlots, k("a"), k("c"))
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	start = slot.Submit(txnA).Number
	slot.Submit(txnB)
	finish = slot.Submit(txnC).Number
	// Fetch a batch of transactions, including keyspace c
	batch = slot.Slice(start, finish+timer.MaxSlots, k("a"), k("d"))
	if len(batch) != 3 {
		t.Errorf("expected 3 transactions but got %d", len(batch))
	}
}

func doNothing(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return
}

func submitTransactions(slot *Slot) {
	for i := 0; i < 100; i++ {
		a := slot.Submit(transactions.NewMock(conflicts("a", "b"), conflicts("a", "b"), doNothing))
		b := slot.Submit(transactions.NewMock(conflicts("b", "c"), conflicts("b", "c"), doNothing))
		c := slot.Submit(transactions.NewMock(conflicts("c", "d"), conflicts("c", "d"), doNothing))
		println("submit\t", a.Number, b.Number, c.Number)
		time.Sleep(1 * 1000 * 1000)
	}
}

func sliceTransactions(t *testing.T, slot *Slot, checkpoint int64, expect int) {
	count := 0
	since := checkpoint
	batchSize := int64(1 * 1000 * 1000)
	for i := 0; i < 200; i++ {
		until := since + batchSize
		batch := slot.Slice(since, until, k("a"), k("d"))
		join := make([]string, len(batch))
		for i, txn := range batch {
			join[i] = strconv.FormatInt(txn.Number, 10)
		}
		println("slice\t", since, "-", until, strings.Join(join, ", "))
		count += len(batch)
		since = until
		println("total\t", count)
	}
	if count < expect {
		t.Error("counted", count, "txns")
	}
}

func TestReadBatches(t *testing.T) {
	checkpoint := timer.Now(0) / 1000000 * 1000000
	slot := Connect(kvsmock.Mem(), 1, checkpoint)
	go submitTransactions(slot)
	sliceTransactions(t, slot, checkpoint, 300)
}

func TestManyClients(t *testing.T) {
	checkpoint := timer.Now(0)
	slot := Connect(kvsmock.Mem(), 1, checkpoint)
	for i := 0; i < 5; i++ {
		go submitTransactions(slot)
	}
	sliceTransactions(t, slot, checkpoint, 300*5)
}
