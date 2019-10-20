package sequencer

import (
	"context"
	"log"
	"testing"
	"time"

	"go.etcd.io/etcd/client"
	"go.etcd.io/etcd/embed"
)

func launchEtcd() *embed.Etcd {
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
	return e
}

var etcdServer = launchEtcd()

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

var etcdClient = connectToEtcd()

func TestEtcd(t *testing.T) {
	etcd := client.NewKeysAPI(etcdClient)
	// set "/foo" key with "bar" value
	log.Print("Setting '/foo' key with 'bar' value")
	resp, err := etcd.Set(context.Background(), "/foo", "bar", nil)
	if err != nil {
		t.Fatal(err)
	} else {
		// print common key info
		log.Printf("Set is done. Metadata is %q\n", resp)
	}
	// get "/foo" key's value
	log.Print("Getting '/foo' key value")
	resp, err = etcd.Get(context.Background(), "/foo", nil)
	if err != nil {
		t.Fatal(err)
	} else {
		// print common key info
		log.Printf("Get is done. Metadata is %q\n", resp)
		// print value
		log.Printf("%q key has %q value\n", resp.Node.Key, resp.Node.Value)
	}
}
