package sequencer

import (
	"log"
	"sync"
	"time"

	"go.etcd.io/etcd/client"
	"go.etcd.io/etcd/embed"
)

func connectToEtcd() client.Client {
	cfg := client.Config{
		Endpoints: []string{"http://127.0.0.1:2379"},
		Transport: client.DefaultTransport,
		// set timeout per request to fail fast when the target endpoint is unavailable
		HeaderTimeoutPerRequest: time.Second,
	}
	c, err := client.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	return c
}

var etcdServer struct {
	sync.Once
	etcd *embed.Etcd
}

func LaunchEmbeddedEtcd() {
	etcdServer.Do(func() {
		cfg := embed.NewConfig()
		cfg.Dir = "default.etcd"
		e, err := embed.StartEtcd(cfg)
		if err != nil {
			log.Fatal(err)
		}
		select {
		case <-e.Server.ReadyNotify():
			log.Printf("Server is ready!")
		case <-time.After(60 * time.Second):
			e.Server.Stop() // trigger a shutdown
			log.Printf("Server took too long to start!")
		}
		etcdServer.etcd = e
	})
}
