package mocks

import (
	"net"
	"net/rpc"
	"os"
	"strconv"

	"github.com/georgewfraser/calvinist/globals"
)

const RocksDir = "./.rocksdb"
const LogDir = "./.xlog"
const SchedPort = globals.DefaultPort + 100
const SeqPort = globals.DefaultPort + 200
const StorePort = globals.DefaultPort + 300

func Servers(startPort int) (servers [globals.P]*rpc.Server, clients [globals.P]*rpc.Client, cleanup func()) {
	os.RemoveAll(RocksDir)
	os.RemoveAll(LogDir)
	var listeners [globals.P]net.Listener
	for i := 0; i < globals.P; i++ {
		port := startPort + i
		listeners[i], servers[i] = newServer(port)
		clients[i] = newClient(port)
	}
	cleanup = func() {
		for i := 0; i < globals.P; i++ {
			clients[i].Close()
			listeners[i].Close()
		}
		os.RemoveAll(RocksDir)
		os.RemoveAll(LogDir)
	}
	return
}

func newServer(port int) (net.Listener, *rpc.Server) {
	var server rpc.Server
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		panic(err)
	}
	go server.Accept(listener)
	return listener, &server
}

func newClient(port int) *rpc.Client {
	client, err := rpc.Dial("tcp", "localhost:"+strconv.Itoa(port))
	if err != nil {
		panic(err)
	}
	return client
}
