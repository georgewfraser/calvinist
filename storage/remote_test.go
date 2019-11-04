package storage

import (
	"testing"

	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/mocks"
	"github.com/georgewfraser/hobbes/txns"
)

func TestRemoteRead(t *testing.T) {
	dir := "../.rocksdb/TestRemoteRead"
	defer cleanup(dir)
	listener, server := mocks.RpcServer(globals.DefaultPort)
	defer listener.Close()
	local := NewLocal(0, dir, server)
	defer local.Close()
	var row txns.Row
	row.Key.Table = 1
	row.Key.Key = []byte("a")
	row.Value.Value = []byte("A")
	local.Put(row)
	remote := NewRemote("localhost", globals.DefaultPort)
	defer remote.Close()
	fetch := remote.Get(row.Key)
	if string(fetch.Value.Value) != "A" {
		t.Error(string(fetch.Value.Value))
	}
}
