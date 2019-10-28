package server

import (
	"github.com/georgewfraser/hobbes/scheduler"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

type Node struct {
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
