package sequencer

import (
	"bytes"
	"sort"
	"testing"

	"github.com/georgewfraser/hobbes/kvs"
	"github.com/georgewfraser/hobbes/transactions"
)

type row struct {
	versions []string
}

func (r row) latest() string {
	return r.versions[len(r.versions)-1]
}

type mockTable struct {
	rows map[string]row
}

type mockStore struct {
	tables map[string]mockTable
}

func (t mockTable) Get(key, value []byte, version int64) {
	panic("TODO")
}

type rowSorter []kvs.Row

func (t rowSorter) Len() int {
	return len(t)
}
func (t rowSorter) Swap(i, j int) {
	t[i], t[j] = t[j], t[i]
}
func (t rowSorter) Less(i, j int) bool {
	return bytes.Compare(t[i].Key, t[j].Key) < 0
}
func (t mockTable) Tail(fromKey []byte) []kvs.Row {
	filter := make([]kvs.Row, 0)
	for key, row := range t.rows {
		keyb := []byte(key)
		if bytes.Compare(fromKey, keyb) <= 0 {
			value := row.latest()
			filter = append(filter, kvs.Row{
				Key:   keyb,
				Value: []byte(value),
			})
		}
	}
	sort.Sort(rowSorter(filter))
	return filter
}
func (t mockTable) Put(key, value []byte) int64 {
	keyString := string(key)
	row := t.rows[keyString]
	row.versions = append(row.versions, string(value))
	t.rows[keyString] = row
	return int64(len(row.versions))
}
func (t mockTable) Delete(key []byte) {
	panic("TODO")
}
func (s mockStore) Table(namespace, table string) kvs.Table {
	key := namespace + "." + table
	if _, present := s.tables[key]; !present {
		s.tables[key] = mockTable{map[string]row{}}
	}
	return s.tables[key]
}

func TestPutAndGet(t *testing.T) {
	Connect(mockStore{map[string]mockTable{}}, 1)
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
	Submit(txnA)
	Submit(txnB)
	Submit(txnC)
	batch := Recent(0, a, c)
	if len(batch.Transactions) != 2 {
		t.Errorf("expected 2 transactions but got %d", len(batch.Transactions))
	}
	Submit(txnA)
	Submit(txnB)
	Submit(txnC)
	batch = Recent(0, a, []byte("d"))
	if len(batch.Transactions) != 3 {
		t.Errorf("expected 3 transactions but got %d", len(batch.Transactions))
	}
}
