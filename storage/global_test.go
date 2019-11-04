package storage

import (
	"reflect"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/txns"
)

func TestGlobal(t *testing.T) {
	// Create 4-partition DB
	dir := "../.rocksdb/TestGlobal"
	defer cleanup(dir)
	// Generate fake data
	// Create 4 dbs
	var locals [4]Local
	for i := range locals {
		listener, server := mocks.RpcServer(globals.DefaultPort + i)
		defer listener.Close()
		locals[i] = NewLocal(i, dir, server)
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
	txns.SortRows(rows[:])
	// Create a global view
	var parts [4]txns.Reader
	for i := range parts {
		if i == 0 {
			parts[i] = locals[i]
		} else {
			remote := NewRemote("localhost", globals.DefaultPort+i)
			defer remote.Close()
			parts[i] = remote
		}
	}
	global := NewLowIsolationReader(parts[:])
	// Check that fake data can be accessed from global view
	for _, row := range rows {
		fetch := global.Get(row.Key)
		if fetch.String() != row.String() {
			t.Error(fetch.String())
		}
	}
	var until txns.Key
	until.Table = 1
	until.Key = []byte(string('a' + len(rows)))
	if pebble.DefaultComparer.Compare(rows[0].Key.Encode(), until.Encode()) >= 0 {
		t.Fatal()
	}
	scan := global.Scan(rows[0].Key, until)
	if len(scan) != len(rows) {
		t.Fatal(len(scan))
	}
	for i := range rows {
		if !reflect.DeepEqual(scan[i], rows[i]) {
			t.Errorf("%v != %v", scan[i], rows[i])
		}
	}
}
