package server

import (
	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/scheduler"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
	"go.etcd.io/etcd/client"
)

type Node struct {
	etcd      client.KeysAPI
	sequencer *sequencer.Slot
	scheduler *scheduler.Partition
}

func (node *Node) Execute(txn txns.Txn, reply *[]storage.Row) error {
	var hello storage.Row
	hello.Key.Table = 1
	hello.Key.Key = []byte("a")
	hello.Value.Value = []byte("Hello, world!")
	*reply = []storage.Row{hello}
	return nil
}

func Start(cfg config.Cluster) *Node {
	return &Node{
		etcd: client.NewKeysAPI(sequencer.Etcd()),
		// TODO
	}
}
