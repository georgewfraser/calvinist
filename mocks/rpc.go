package mocks

import (
	"net"
	"net/rpc"
	"strconv"
)

func RpcServer(port int) (net.Listener, *rpc.Server) {
	var server rpc.Server
	listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		panic(err)
	}
	go server.Accept(listener)
	return listener, &server
}
