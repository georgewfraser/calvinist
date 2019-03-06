# Bootstrapping multi-key transactions

**Given** a distributed, durable key-value store.

A **transaction processor** is an instance responsible for processing all transactions that *write* a segment of the keyspace. Each processor is a **reader**, a **writer**, or both, in each transaction.

A **replica** is a set of transaction processors in a single availability zone that span the entire keyspace.

A **sequencer** is an instance responsible for placing each transaction into a global log.

In practice, every node in a replica acts as both a sequencer and a transaction processor.

## A distributed transaction

### Step 1: place the transaction in the log

1. A **client** submits a deterministic transaction to any sequencer in the nearest replica.
2. The sequencer shares this transaction with the corresponding sequencer in every other replica, using etcd.
3. Forward the transaction to each processor that participates in the transaction.

Each transaction has **read version** `t`, which is simply the position of the transaction in the log.
Each transaction also has a **write version** `u = t + delay`. 
`delay` is a prediction of how long it will take to proocess the transaction.

|Txn| |
|-|-|
|t|Read version|
|...| |
|u|Write version|
|...| |

### Step 2: Advance the database state to `t`
Before we can read the database at state `t`, we need to decide if each previous transaction committed.

1. For each buffered transaction that writes to version `t`:
1. Wait for votes to commit or abort from every writer.
2. If every writer voted to commit, flush buffered writes to storage.

### Step 3: shuffle the read set
We can now read a consistent snapshot of the database at version `t`.

1. Read every local value in the read set.
2. Forward these values to every writer.

### Step 4: execute the transaction logic
A short time later, on a different thread, each writer needs to execute the transaction logic.

1. Wait for all remote reads to arrive.
2. Execute the transaction logic, buffering all local writes. 
3. If any local keys conflict with the write set of any transaction between `t` and `u`, fail the transaction.

(3) effectively presumes that every transaction between `t` and `u` committed.

### Step 5: vote to commit
At this point, the transaction has succeeded or failed on each writer.

1. Forward my vote to commit or abort to all other writers in the transaction.
2. Place the transaction in the buffer of uncommitted transactions.

## Choosing `delay`

Choosing a good value of `delay` is critical for performance.
The maximum rate at which we can update the same key is `1 / duration(delay)`.
But if `delay` is too short, the transaction execution thread will stall waiting for the read thread to collection votes, flush writes, and forward remote reads.

To predict execution time, a sequencer tries to prove that:
- A transaction will execute on a single processor
- Its read set is still in memory

| Partitions/Read set | Hot | Cold |
| - | - | - |
| Single | 1 transaction | cold read latency |
| Multiple | 2 * remote read latency | 2 * RRL + CRL |

The simplest case is a single-partition transaction on in-memory data, which can be expected to complete in a single cycle.

The remote read latency and the cold read latency can be estimated continuously by each transaction processor. 

Finally, we have to convert the prediction from units of *time* to units of *transactions*. 

## Recovering from failure

Each processor checkpoints periodically by writing the most recent completed transaction to a special table `System.Processors`.