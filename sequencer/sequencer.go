package sequencer

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/georgewfraser/hobbes/config"
	"github.com/georgewfraser/hobbes/meta"
	"github.com/georgewfraser/hobbes/storage"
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
	slots     []*Slot
	catalog   *meta.Catalog
	counter   *timer.Timer
	nextBatch []txns.Txn
	prevBatch struct {
		until int64
		txns  []txns.Txn
	}
}

// Connect to the backing key-value store
func Connect(cfg config.Cluster) []*Slot {
	slots := make([]*Slot, cfg.Partitions)
	for slot := 0; slot < cfg.Partitions; slot++ {
		slots[slot] = &Slot{
			etcd:    client.NewKeysAPI(Etcd()),
			slot:    slot,
			slots:   slots,
			catalog: meta.Connect(cfg.Store),
			counter: timer.New(slot, cfg.Snapshot),
		}
	}
	return slots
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

// Batch of recent transactions within a key range.
func (s *Slot) Batch(untilTxn int64, partition int) []txns.Txn {
	var result []txns.Txn
	for _, slot := range s.slots {
		part := slot.partialBatch(untilTxn, partition)
		result = append(result, part...)
	}
	sort.Sort(txnSorter(result))
	return result
}

func (s *Slot) partialBatch(untilTxn int64, partition int) []txns.Txn {
	if untilTxn%timer.BatchSizeNs != 0 {
		panic(fmt.Sprint(untilTxn, " is not a batch edge"))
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
		if s.partitionContainsAny(partition, txn.WriteSet()) {
			filter = append(filter, txn)
		}
	}

	return filter
}

func (s *Slot) partitionContainsAny(partition int, keys []storage.Key) bool {
	for _, key := range keys {
		home := s.catalog.Partition(key, len(s.slots))
		if home == partition {
			return true
		}
	}
	return false
}

type txnSorter []txns.Txn

func (s txnSorter) Len() int {
	return len(s)
}
func (s txnSorter) Less(i, j int) bool {
	return s[i].Number < s[j].Number
}
func (s txnSorter) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
