package mocks

import (
	"log"
	"sync"
	"time"

	"go.etcd.io/etcd/embed"
)

var etcdServer sync.Once

// LaunchEmbeddedEtcd launches a local etcd server on this instance
func LaunchEmbeddedEtcd() {
	etcdServer.Do(func() {
		cfg := embed.NewConfig()
		cfg.Dir = "../.etcd"
		e, err := embed.StartEtcd(cfg)
		if err != nil {
			panic(err)
		}
		select {
		case <-e.Server.ReadyNotify():
			log.Printf("server is ready!")
		case <-time.After(60 * time.Second):
			e.Server.Stop() // trigger a shutdown
			log.Printf("server took too long to start!")
		}
	})
}
