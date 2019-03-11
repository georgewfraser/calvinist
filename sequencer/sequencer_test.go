package sequencer

import (
	"testing"

	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/transactions"
)

func TestPutAndGet(t *testing.T) {
	server := Connect(kvsmock.Mem(), 1)
	a := []byte("a")
	b := []byte("b")
	c := []byte("c")
	txnA := transactions.Encode(transactions.MockTransaction{
		Reads:  [][]byte{a},
		Writes: [][]byte{a},
	})
	txnB := transactions.Encode(transactions.MockTransaction{
		Reads:  [][]byte{b},
		Writes: [][]byte{b},
	})
	txnC := transactions.Encode(transactions.MockTransaction{
		Reads:  [][]byte{c},
		Writes: [][]byte{c},
	})
	// Submit 3 transactions
	start := server.Submit(txnA)
	server.Submit(txnB)
	finish := server.Submit(txnC)
	// Fetch a batch of transactions, excluding keyspace c
	batch := server.Slice(start, finish+1, a, c)
	if len(batch) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch))
	}
	// Submit 3 new transactions
	start = server.Submit(txnA)
	server.Submit(txnB)
	finish = server.Submit(txnC)
	// Fetch a batch of transactions, including keyspace c
	batch = server.Slice(start, finish+1, a, []byte("d"))
	if len(batch) != 3 {
		t.Errorf("expected 3 transactions but got %d", len(batch))
	}
}
