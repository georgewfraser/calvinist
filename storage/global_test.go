package storage

import (
	"os"
	"reflect"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/txns"
)

func TestGlobalGet(t *testing.T) {
	withTestDb(func(locals [globals.Partitions]Local, global Global) {
		rows := generateFakeData(locals)
		t.Run("get each row", func(t *testing.T) {
			for _, row := range rows {
				fetch := global.Get(row.Key)
				if fetch.String() != row.String() {
					t.Error(fetch.String())
				}
			}
		})
		var until txns.Key
		until.Table = 1
		until.Key = []byte(string('a' + len(rows)))
		t.Run("compare until key", func(t *testing.T) {
			if pebble.DefaultComparer.Compare(rows[0].Key.Encode(), until.Encode()) >= 0 {
				t.Fatal()
			}
		})
		t.Run("scan a range", func(t *testing.T) {
			scan := global.Scan(rows[0].Key, until)
			if len(scan) != len(rows) {
				t.Fatal(len(scan))
			}
			for i := range rows {
				if !reflect.DeepEqual(scan[i], rows[i]) {
					t.Errorf("%v != %v", scan[i], rows[i])
				}
			}
		})
	})
}

func withTestDb(test func(locals [globals.Partitions]Local, global Global)) {
	// Clean up previous test iterations
	dir := "../.rocksdb"
	defer os.RemoveAll(dir)
	// Create local databases
	var locals [globals.Partitions]Local
	for i := range locals {
		listener, server := mocks.RpcServer(globals.DefaultPort + i)
		defer listener.Close()
		locals[i] = NewLocal(i, dir, server)
		defer locals[i].Close()
	}
	// Create a global view
	var parts [globals.Partitions]txns.Reader
	for i := range parts {
		if i == 0 {
			parts[i] = locals[i]
		} else {
			remote := NewRemote("localhost", globals.DefaultPort+i)
			defer remote.Close()
			parts[i] = remote
		}
	}
	global := NewGlobal(parts)
	// Run tests
	test(locals, global)
}

func generateFakeData(locals [globals.Partitions]Local) []txns.Row {
	var rows [26]txns.Row
	for i := range rows {
		var row txns.Row
		row.Key.Table = 1
		row.Key.Key = []byte(string('a' + i))
		row.Value.Value = []byte(string('A' + i))
		rows[i] = row
		p := row.Partition()
		locals[p].Put(row)
	}
	txns.SortRows(rows[:])
	return rows[:]
}
