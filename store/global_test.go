package store

import (
	"net/rpc"
	"reflect"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/calvinist/globals"
	"github.com/georgewfraser/calvinist/mocks"
	"github.com/georgewfraser/calvinist/txns"
)

func TestGlobalGet(t *testing.T) {
	clients, storage, cleanup := mockServers()
	defer cleanup()
	rows := generateFakeData(storage)
	t.Run("get each row", func(t *testing.T) {
		for _, row := range rows {
			fetch := Global(clients).Get(row.Key)
			if fetch.String() != row.String() {
				t.Error(fetch.String())
			}
		}
	})
	until := key(len(rows))
	t.Run("compare until key", func(t *testing.T) {
		if pebble.DefaultComparer.Compare(rows[0].Key.Encode(), until.Encode()) >= 0 {
			t.Fatal()
		}
	})
	t.Run("scan a range", func(t *testing.T) {
		scan := Global(clients).Scan(rows[0].Key, until)
		if len(scan) != len(rows) {
			t.Fatal(len(scan))
		}
		for i := range rows {
			if !reflect.DeepEqual(scan[i], rows[i]) {
				t.Errorf("%v != %v", scan[i], rows[i])
			}
		}
	})
}

func mockServers() (clients [globals.P]*rpc.Client, storage [globals.P]Storage, cleanup func()) {
	servers, clients, cleanup := mocks.Servers(mocks.StorePort)
	for i := 0; i < globals.P; i++ {
		storage[i] = NewStorage(i, mocks.RocksDir)
		servers[i].Register(storage[i])
	}
	return
}

func generateFakeData(storage [globals.P]Storage) []txns.Row {
	var rows [26]txns.Row
	for i := range rows {
		var row txns.Row
		row.Key = key(i)
		row.Value.Value = []byte(string('A' + i))
		rows[i] = row
		p := row.Partition()
		storage[p].Put(row)
	}
	txns.SortRows(rows[:])
	return rows[:]
}

func key(i int) txns.Key {
	var a txns.Key
	a.Table = 1
	a.Key = []byte(string('a' + i))
	return a
}
