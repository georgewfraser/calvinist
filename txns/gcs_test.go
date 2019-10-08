package txns

import (
	"context"
	"fmt"
	"io/ioutil"
	"math/rand"
	"testing"
	"time"

	"cloud.google.com/go/storage"
)

func TestGcs(t *testing.T) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		t.Error(err)
	}
	bkt := client.Bucket("fivetran-scratch")
	const n = 25
	var files [n]string

	println("Writes")
	for i := 0; i < n; i++ {
		start := time.Now()
		key := fmt.Sprintf("bench/Write%05d.txt", rand.Intn(100000))
		value := time.Now().String()
		obj := bkt.Object(key)
		w := obj.NewWriter(ctx)
		// Write some text to obj. This will either create the object or overwrite whatever is there already.
		n, err := w.Write([]byte(value))
		if n != len(value) {
			t.Error("wrote", n, "bytes")
		}
		if err != nil {
			t.Error(err)
		}
		// Close, just like writing a file.
		if err := w.Close(); err != nil {
			t.Error(err)
		}
		duration := time.Since(start)
		println(duration.String())
		files[i] = key
	}

	println("Reads")
	for i := 0; i < n; i++ {
		start := time.Now()
		key := files[i]
		obj := bkt.Object(key)
		// Read it back.
		r, err := obj.NewReader(ctx)
		if err != nil {
			t.Error(err)
		}
		defer r.Close()
		read, err := ioutil.ReadAll(r)
		if err != nil {
			t.Error(err)
		}
		if string(read) == "" {
			t.Error(read)
		}
		duration := time.Since(start)
		println(duration.String())
	}
}
