# Bootstrapping multi-key transactions

**Given** a durable key-value store.

A **sequencer** receives transactions from clients and records them in a global transaction log.

The **transaction log** has one **slot** for each sequencer:

|  Time / Slot | a | b | c |
| --- | --- | --- | --- |
|  1 | t1 | t2 | t3 |
|  2 | t4 | t5 | t6 |
|  3 | t7 | t8 | t9 |

Conceptually, there is one transaction for every tick of the clock on every slot.
In practice the log will be extremely sparse.

The rest of the database is *deterministic*, so once a transaction has been entered in the log, it is predestined to either commit or abort.

A **transaction processor** executes the transactions in the log.

## Executing a single transaction

### Step 1: Place the transaction in the log
1. A client submits a transaction to any sequencer.
2. The sequencer appends the transaction to the log.

Each transaction has **read version** `t`, which is simply the position of the transaction in the log.
Each transaction also has a **write version** `u = t + delay`. 
`delay` is a prediction of how long it will take to process the transaction.

|Txn| |
|-|-|
|t|Read version|
|...| |
|u|Write version|
|...| |

The longer `delay`, the more transactions can be run concurrently. In this example, `delay` is 5, so 5 transactions can run concurrently:

|  Transaction / Time | T+0 | T+1 | T+2 | T+3 | T+4 | T+5 | T+6 | T+7 | T+8 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
|  t1 | Read | ... | Execute | Vote | ... |  |  |  |  |
|  t2 |  | R | ... | E | V | ... |  |  |  |
|  t3 |  |  | R | ... | E | V | ... |  |  |
|  t4 |  |  |  | R | ... | E | V | ... |  |
|  t5 |  |  |  |  | R | ... | E | V | ... |

### Step 2: Shuffle transactions
Once transactions have been durable stored in the log, we need to circulate each transaction to every participant in that transaction.

1. On each transaction processor, request a batch of recent transactions from each sequencer.
2. On each sequencer, read a batch of transactions out of the log.
3. Analyze the write set of each transaction.
4. Divide the batch into micro-batches based on segments of the key space.
5. Serve requests from sequencers with precomputed micro-batches.

### Step 3: Remote reads
1. On each writer of transaction `t`:
2. For each key in the read set:
3. Ask the transaction processor managing the key for its value at `t`.

### Step 4: Execute the transaction logic
1. Execute the transaction logic, buffering all local writes. 
2. Wait for the local state to reach `u`.
2. If any local key was modified between `t` and `u`, fail the transaction.

(3) effectively presumes that every transaction between `t` and `u` committed.

### Step 5: Vote to commit
1. Ask each writer if it voted to commit.
2. If every writer voted to commit, flush buffered writes to storage.
3. If this is the last transaction that writes `u`, advance the local state to `u`.

## Choosing `delay`

Choosing a good value of `delay` is critical for performance.
The maximum rate at which we can update the same key is `1 / duration(delay)`.
But if `delay` is too short, the transaction execution thread will stall waiting for the read thread to collection votes, flush writes, and forward remote reads.

A transaction will execute quickly if:
- It executes on a single processor
- Its read set is still in memory

| Partitions/Read set | Hot | Cold |
| - | - | - |
| Single | 1 transaction | cold read latency |
| Multiple | 2 * remote read latency | 2 * RRL + CRL |

The simplest case is a single-partition transaction on in-memory data, which can be expected to complete in a single cycle.

The remote read latency and the cold read latency can be estimated continuously by each transaction processor. 

Finally, we have to convert the prediction from units of *time* to units of *transactions*. 

## Clock synchronization

Because the clocks of different sequencers are always slightly out-of-sync,
"fast" slots will have more transactions than "slow" slots:

|  Time / Slot | a | b | c |
| --- | --- | --- | --- |
|  1 | t1 | t2 | t3 |
|  2 | t4 | - | t6 |
|  3 | t7 | - | t9 |

In this example, slot `b` has a slow clock, so `t5` and `t8` have not yet been filled.
The transaction processors consume transactions strictly in-order, 
so each transaction processor will always wait for the slowest slot to catch up.
This introduces a fixed latency to the system but does not affect correctness.

For this reason, all sequencers should always be placed in the same datacenter.
As long as the underlying datastore is multi-regional, 
the database can recover from a regional outage 
by launching a new set of sequencers in a different region.

## Balancing transaction processors

If one part of the keyspace becomes "hot", the keyspace must to be re-balanced to maximize throughput. 

## Recovering from failure

Each processor checkpoints periodically by writing the most recent completed transaction to a special table `Processors`. If a transaction processor fails, when it restarts it reads the most recent checkpoint from `Processors`, and begins processing transactions from that point.