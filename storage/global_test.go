package storage

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/txns"
)

func TestPebbleIter(t *testing.T) {
	dir := "../.rocksdb/TestPebbleIter"
	db := newDB(dir)
	defer cleanup(dir)
	a, b := []byte("a"), []byte("b")
	A, B := []byte("A"), []byte("B")
	db.Set(a, A, &writeAsync)
	db.Set(b, B, &writeAsync)
	iter := db.NewIter(&pebble.IterOptions{
		LowerBound: a,
		UpperBound: b,
	})
	defer iter.Close()
	if !iter.First() {
		t.Fatal("no first value")
	}
	if !iter.Valid() {
		t.Fatal("invalid")
	}
	if !bytes.Equal(iter.Key(), a) {
		t.Fatal(string(iter.Key()))
	}
	if !bytes.Equal(iter.Value(), A) {
		t.Fatal(string(iter.Value()))
	}
}

func TestScan(t *testing.T) {
	dir := "../.rocksdb/TestPebbleIter"
	db := NewLocal(dir, 0)
	defer cleanup(dir)
	a, b := []byte("a"), []byte("b")
	A, B := []byte("A"), []byte("B")
	var rowA txns.Row
	rowA.Key.Table = 1
	rowA.Key.Key = a
	rowA.Value.Value = A
	db.Put(rowA)
	var rowB txns.Row
	rowB.Key.Table = 1
	rowB.Key.Key = b
	rowB.Value.Value = B
	db.Put(rowB)
	scan := db.Scan(rowA.Key, rowB.Key)
	if len(scan) != 1 {
		t.Fatal(len(scan))
	}
}

func TestGlobal(t *testing.T) {
	// Create 4-partition DB
	dir := "../.rocksdb/TestGlobal"
	defer cleanup(dir)
	// Generate fake data
	rows := generateAlphabet(dir)
	txns.SortRows(rows[:])
	// Check that fake data can be accessed from global view
	var until txns.Key
	until.Table = 1
	until.Key = []byte(string('a' + len(rows)))
	reader := NewLowIsolationReader(dir, 0, 4)
	if pebble.DefaultComparer.Compare(rows[0].Key.Encode(), until.Encode()) >= 0 {
		t.Fatal()
	}
	scan := reader.Scan(rows[0].Key, until)
	if len(scan) != len(rows) {
		t.Fatal(len(scan))
	}
	for i := range rows {
		if !reflect.DeepEqual(scan[i], rows[i]) {
			t.Errorf("%v != %v", scan[i], rows[i])
		}
	}
}

func generateAlphabet(dir string) []txns.Row {
	// Create 4 dbs
	var locals [4]Local
	for i := range locals {
		locals[i] = NewLocal(dir, i)
		defer locals[i].Close()
	}
	// Generate fake data
	var rows [26]txns.Row
	for i := range rows {
		var row txns.Row
		row.Key.Table = 1
		row.Key.Key = []byte(string('a' + i))
		row.Value.Value = []byte(string('A' + i))
		rows[i] = row
		p := row.Partition(len(locals))
		locals[p].Put(row)
	}
	return rows[:]
}
