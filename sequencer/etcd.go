package sequencer

import (
	"log"
	"net"
	"sync"
	"time"

	"go.etcd.io/etcd/client"
	"go.etcd.io/etcd/embed"
)

func connectToEtcd() client.Client {
	cfg := client.Config{
		Endpoints:               []string{"http://127.0.0.1:2379"},
		Transport:               client.DefaultTransport,
		HeaderTimeoutPerRequest: time.Second * 5,
	}
	c, err := client.New(cfg)
	if err != nil {
		panic(err)
	}
	return c
}

// TODO it would be better to do this in a fork
var etcdServer sync.Once

func LaunchEmbeddedEtcd() {
	etcdServer.Do(doLaunchEmbeddedEtcd)
}

func doLaunchEmbeddedEtcd() {
	cfg := embed.NewConfig()
	cfg.Dir = "default.etcd"
	e, err := embed.StartEtcd(cfg)
	if err, isOpError := err.(*net.OpError); isOpError && err.Op == "listen" {
		log.Print("etcd is already running: ", err)
		return
	}
	if err != nil {
		panic(err)
	}
	select {
	case <-e.Server.ReadyNotify():
		log.Printf("Server is ready!")
	case <-time.After(60 * time.Second):
		e.Server.Stop() // trigger a shutdown
		log.Printf("Server took too long to start!")
	}
}
