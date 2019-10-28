package scheduler

import (
	"testing"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/txns"
)

func TestExecute(t *testing.T) {
	storage.Put(config.Default.Store, row(1, "a", "a"))
	storage.Put(config.Default.Store, row(1, "b", "b"))
	scheds := Connect(config.Default)
	for _, sched := range scheds {
		sched.Submit(txns.ReadWriteAB)
	}
	for _, sched := range scheds {
		sched.RunOneTxn()
	}
	after := storage.Get(config.Default.Store, key(1, "a"))
	if after.Format() != "1.a = A" {
		t.Error(after.Format())
	}
}

func row(table int32, k, v string) storage.Row {
	return storage.Row{Key: key(table, k), Value: storage.Value{Value: []byte(v)}}
}

func key(table int32, key string) storage.Key {
	return storage.Key{Table: table, Key: []byte(key)}
}
