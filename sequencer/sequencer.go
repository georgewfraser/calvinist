package sequencer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/georgewfraser/hobbes/timer"
	"github.com/georgewfraser/hobbes/txns"
	"go.etcd.io/etcd/client"
)

const maxBatchSize = timer.BatchSizeNs / timer.TargetExecutionTimeNs

// Slot is a single sequencer that writes one slot of the transaction log
type Slot struct {
	sync.Mutex
	etcd      client.KeysAPI
	slot      int
	counter   *timer.Timer
	nextBatch []txns.Txn
	prevBatch struct {
		until int64
		txns  []txns.Txn
	}
}

// Connect to the backing key-value store
func Connect(slot int, checkpoint int64) *Slot {
	etcdClient := connectToEtcd()
	return &Slot{
		etcd:    client.NewKeysAPI(etcdClient),
		slot:    slot,
		counter: timer.New(slot, checkpoint),
	}
}

// Submit a single transaction for addition to the log
func (s *Slot) Submit(txn txns.Txn) int64 {
	s.Lock()
	defer s.Unlock()

	txn.Number = s.counter.Tick()
	s.nextBatch = append(s.nextBatch, txn)
	return txn.Number
}

var deleteAfter1Hour = client.SetOptions{
	TTL: time.Hour,
}

// Flush waiting transactions up to untilTxn
func (s *Slot) flush(untilTxn int64) {
	// Wait for untilTxn to pass.
	// Once untilTxn has passed, it's impossible for a new transaction to enter the time window [sinceTxn, untilTxn).
	for timer.Now(s.slot) < untilTxn {
		wait := time.Duration(untilTxn - timer.Now(s.slot))
		time.Sleep(wait)
	}

	// Slice out transactions up to untilTxn
	s.Lock()
	defer s.Unlock()
	i := 0
	for i < len(s.nextBatch) && s.nextBatch[i].Number < untilTxn {
		i++
	}
	currentBatch := s.nextBatch[:i]
	s.nextBatch = s.nextBatch[i:]

	// Store batch of transactions in etcd
	if len(currentBatch) > 0 {
		key := fmt.Sprintf("%d/%d", s.slot, untilTxn)
		value := string(txns.Encode(currentBatch))
		_, err := s.etcd.Set(context.Background(), key, value, &deleteAfter1Hour)
		if err != nil {
			panic(err)
		}
	}
}

func rangeContainsAny(fromKey, untilKey []byte, writes []txns.Range) bool {
	for _, w := range writes {
		if txns.Less(fromKey, w.Until) && txns.Less(w.Since, untilKey) {
			return true
		}
	}
	return false
}

// Slice a batch of recent transactions based on transaction and key ranges.
func (s *Slot) Slice(untilTxn int64, fromKey, untilKey []byte) []txns.Txn {
	if untilTxn%timer.BatchSizeNs != int64(s.slot) {
		panic(fmt.Sprint(untilTxn, " is not a batch edge for slot ", s.slot))
	}

	if s.prevBatch.until != untilTxn {
		// Flush waiting transactions to etcd
		s.flush(untilTxn)

		// Fetch block of transactions from etcd
		key := fmt.Sprintf("%d/%d", s.slot, untilTxn)
		resp, err := s.etcd.Get(context.Background(), key, nil)
		if client.IsKeyNotFound(err) {
			s.prevBatch.txns = nil
		} else if err != nil {
			panic(err)
		} else {
			s.prevBatch.txns = txns.Decode(resp.Node.Value)
		}

		// Update cache cursor
		s.prevBatch.until = untilTxn
	}

	// Select transactions in recentBuffer that match key range [fromKey, untilKey)
	var filter []txns.Txn
	for _, txn := range s.prevBatch.txns {
		writes := txns.Writes(txn)
		if rangeContainsAny(fromKey, untilKey, writes) {
			filter = append(filter, txn)
		}
	}

	return filter
}
