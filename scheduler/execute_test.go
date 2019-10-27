package scheduler

import (
	"testing"
	"time"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/storage"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestExecute(t *testing.T) {
	key := storage.Key{
		Table:    1,
		Key:      []byte("a"),
		Modified: 0,
	}
	config.Default.Store.Set(key.Encode(), []byte("a"), nil)
	scheds := Connect(config.Default)
	setA := txns.Hello
	setA.Number = timer.Now(0)
	batch := []txns.Txn{setA}
	for _, sched := range scheds {
		sched.Execute(batch)
	}
	time.Sleep(time.Millisecond * 100)
	key.Modified = setA.Number
	after, err := config.Default.Store.Get(key.Encode())
	if err != nil {
		panic(err)
	}
	if string(after) != "A" {
		t.Error(string(after))
	}
}
