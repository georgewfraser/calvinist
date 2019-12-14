package storage

import (
	"log"
	"net/rpc"
	"strconv"

	"github.com/georgewfraser/hobbes/txns"
)

// Remote wraps an RPC connection to a remote partition.
type Remote struct {
	client *rpc.Client
}

// NewRemote connects to a remote partition via RPC.
func NewRemote(host string, port int) Remote {
	rpc, err := rpc.Dial("tcp", host+":"+strconv.Itoa(port))
	if err != nil {
		log.Fatal("dialing:", err)
	}
	return Remote{rpc}
}

// Get a key in a remote partition.
func (store Remote) Get(key txns.Key) txns.Row {
	var reply *txns.Row
	err := store.client.Call("Storage.Get", key, &reply)
	if err != nil {
		panic(err)
	}
	return *reply
}

// Scan a range of keys in a remote partition.
func (store Remote) Scan(from, until txns.Key) []txns.Row {
	var reply *[]txns.Row
	err := store.client.Call("Storage.Scan", Scan{from, until}, &reply)
	if err != nil {
		panic(err)
	}
	return *reply
}

// Close the underlying RPC client.
func (store Remote) Close() {
	err := store.client.Close()
	if err != nil {
		log.Print(err)
	}
}
