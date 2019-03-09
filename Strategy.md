# Bootstrapping multi-key transactions

**Given** a durable key-value store.

A **sequencer** receives transactions from clients and records them in a global transaction log.

The **transaction log** is a single table, partitioned on sequencer:

|Sequencer|Number|Transaction|
|-|-|-|
|a|1|insert ...|
|a|2|update ...|
|a|3|delete ...|
|...|
|b|1|insert ...|
|b|2|update ...|
|b|3|delete ...|
|...|

The global order is implied by interleaving the partitions in a round robin: a1, b1, c1, ..., a2, b2, c2...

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

|  Transactions / Time | T+0 | T+1 | T+2 | T+3 | T+4 | T+5 | T+6 | T+7 | T+8 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
|  1 | Read | ... | Execute | Vote | ... |  |  |  |  |
|  2 |  | R | ... | E | V | ... |  |  |  |
|  3 |  |  | R | ... | E | V | ... |  |  |
|  4 |  |  |  | R | ... | E | V | ... |  |
|  5 |  |  |  |  | R | ... | E | V | ... |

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

## Balancing sequencers

Because transactions are interleaved in a strictly round-robin manner, a "hole" in the sequencer will block progress:

|  N / Partition | a | b | c |
| --- | --- | --- | --- |
|  1 | t1 | t2 | t3 |
|  2 | t4 | _ | t6 |
|  3 | t7 | _  | _ |

In this example, because partition `b` does not yet have a transaction `2`, `t6` and `t7` are blocked from proceeding. To prevent this problem, each sequencer inserts a blank transaction every 10ms if it has received no client transactions.

A related problem occurs if the partitions accumulate transactions at different speeds.

## Balancing transaction processors

If one part of the keyspace becomes "hot", the keyspace must to be re-balanced to maximize throughput. 

## Recovering from failure

Each processor checkpoints periodically by writing the most recent completed transaction to a special table `Processors`. If a transaction processor fails, when it restarts it reads the most recent checkpoint from `Processors`, and begins processing transactions from that point.