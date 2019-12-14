package storage

import (
	"net/rpc"
	"reflect"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/txns"
)

func TestGlobalGet(t *testing.T) {
	clients, partitions, cleanup := Mocks()
	defer cleanup()
	rows := generateFakeData(partitions)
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

func Mocks() (clients [globals.Partitions]*rpc.Client, partitions [globals.Partitions]Storage, cleanup func()) {
	servers, clients, cleanup := mocks.Servers()
	for i := 0; i < globals.Partitions; i++ {
		partitions[i] = NewStorage(i, mocks.RocksDir)
		servers[i].Register(partitions[i])
	}
	return
}

func generateFakeData(partitions [globals.Partitions]Storage) []txns.Row {
	var rows [26]txns.Row
	for i := range rows {
		var row txns.Row
		row.Key = key(i)
		row.Value.Value = []byte(string('A' + i))
		rows[i] = row
		p := row.Partition()
		partitions[p].Put(row)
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
