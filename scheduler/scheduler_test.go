package scheduler

import (
	"testing"

	"github.com/georgewfraser/hobbes/sequencer"
	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestFetch(t *testing.T) {
	sequencer.LaunchEmbeddedEtcd()
	fromKey, untilKey := []byte("a"), []byte("z")
	slot0 := sequencer.Connect(0, 0)
	slots := []*sequencer.Slot{slot0}
	sched := Connect(fromKey, untilKey, slots)
	submitted := slot0.Submit(txns.Hello)
	untilTxn := submitted - submitted%timer.BatchSizeNs + timer.BatchSizeNs
	found := sched.Fetch(untilTxn)
	if len(found) != 1 {
		t.Error("found", len(found), "transactions")
	}
	if found[0].Src != txns.Hello.Src {
		t.Error("found", found[0].Src)
	}
}
