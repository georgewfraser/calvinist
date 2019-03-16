package sequencer

import (
	"strconv"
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

func ks(ss ...string) [][]byte {
	bs := make([][]byte, len(ss))
	for i, s := range ss {
		bs[i] = []byte(s)
	}
	return bs
}

func TestPutAndGet(t *testing.T) {
	var txnA = transactions.NewMock(
		ks("a"),
		ks("a"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	var txnB = transactions.NewMock(
		ks("b"),
		ks("b"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	var txnC = transactions.NewMock(
		ks("c"),
		ks("c"),
		func(reads []kvs.Row) (writes []kvs.Row, aborts bool) { return },
	)
	slot := Connect(kvsmock.Mem(), 1)
	// Submit 3 transactions
	start := slot.Submit(txnA).ReadVersion
	slot.Submit(txnB)
	finish := slot.Submit(txnC).ReadVersion
	// Fetch a batch of transactions, excluding keyspace c
	batch := slot.Slice(start, finish+1, k("a"), k("c"))
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	start = slot.Submit(txnA).ReadVersion
	slot.Submit(txnB)
	finish = slot.Submit(txnC).ReadVersion
	// Fetch a batch of transactions, including keyspace c
	batch = slot.Slice(start, finish+1, k("a"), k("d"))
	if len(batch) != 3 {
		t.Errorf("expected 3 transactions but got %d", len(batch))
	}
}

func doNothing(reads []kvs.Row) (writes []kvs.Row, aborted bool) {
	return
}

func TestReadBatches(t *testing.T) {
	x := 1
	println(x)
	slot := Connect(kvsmock.Mem(), 1)
	submitted := make(chan Transaction, 300)
	go (func() {
		for i := 0; i < 100; i++ {
			a := slot.Submit(transactions.NewMock(ks("a"), ks("a"), doNothing))
			b := slot.Submit(transactions.NewMock(ks("b"), ks("b"), doNothing))
			c := slot.Submit(transactions.NewMock(ks("c"), ks("c"), doNothing))
			t.Log("submit\t", a.ReadVersion, b.ReadVersion, c.ReadVersion)
			submitted <- a
			submitted <- b
			submitted <- c
			time.Sleep(10 * 1000 * 1000)
		}
	})()
	count := 0
	counter := timer.New(0, 0)
	for i := 0; i < 110; i++ {
		since, until := counter.Peek(), counter.Tick()
		batch := slot.Slice(since, until, k("a"), k("d"))
		join := make([]string, len(batch))
		for i, txn := range batch {
			join[i] = strconv.FormatInt(txn.ReadVersion, 10)
		}
		t.Log("slice\t", since, "-", until, join)
		for _, txn := range batch {
			expect := <-submitted
			if txn.ReadVersion != expect.ReadVersion {
				t.Error("expected", expect.ReadVersion, "but found", txn.ReadVersion)
			} else {
				t.Log("received\t", txn.ReadVersion)
			}
			count++
		}
		time.Sleep(10 * 1000 * 1000)
	}
	if count < 300 {
		t.Error("counted", count, "txns")
	}
}
