package sequencer

import (
	"context"
	"log"
	"testing"

	"go.etcd.io/etcd/client"
)

func TestEtcd(t *testing.T) {
	LaunchEmbeddedEtcd()
	etcdClient := connectToEtcd()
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

func TestLaunchTwice(t *testing.T) {
	doLaunchEmbeddedEtcd()
	doLaunchEmbeddedEtcd()
}
