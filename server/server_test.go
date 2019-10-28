package server

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"testing"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

func TestServer(t *testing.T) {
	sequencer.LaunchEmbeddedEtcd()
	node := Start(config.Default)
	rpc.Register(node)
	rpc.HandleHTTP()
	l, e := net.Listen("tcp", ":1234")
	if e != nil {
		log.Fatal("listen error:", e)
	}
	go http.Serve(l, nil)
	// Connect
	client, err := rpc.DialHTTP("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("dialing:", err)
	}
	// Synchronous call
	var txn txns.Txn
	var reply []storage.Row
	err = client.Call("Node.Execute", txn, &reply)
	if err != nil {
		log.Fatal("arith error:", err)
	}
	fmt.Print(string(reply[0].Value.Value))
}
