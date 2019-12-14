package sequencer

import (
	"testing"

	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
)

func TestRemotePutAndGet(t *testing.T) {
	withTestDB(func(db testDB) {
		var txnA = txns.Write0a()
		var txnB = txns.Write0e()
		var txnC = txns.Write1b()
		// Submit 3 txns
		db.remotes[0].Submit(txnA)
		db.remotes[0].Submit(txnB)
		db.remotes[0].Submit(txnC)
		// Fetch a batch of transactions from slot 0
		since := int64(0)
		until := (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
		batch := db.remotes[0].Batch(since, until, 0)
		if len(batch) != 2 {
			t.Error(len(batch))
		}
		// Submit 3 new transactions
		db.remotes[0].Submit(txnA)
		db.remotes[0].Submit(txnB)
		db.remotes[0].Submit(txnC)
		// Fetch a batch of transaction from slot 1
		since = until
		until = (txnC.Number/timer.BatchSize.Nanoseconds() + 1) * timer.BatchSize.Nanoseconds()
		batch = db.remotes[0].Batch(since, until, 1)
		if len(batch) != 1 {
			t.Error(len(batch))
		}
	})
}
