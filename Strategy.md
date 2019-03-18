# Bootstrapping multi-key transactions

**Given** a durable key-value store, we'd like to perform multi-key transactions using deterministic execution of a global, partitioned log:

|  Time / Slot | a | b | c |
| --- | --- | --- | --- |
|  1 | t1 | t2 | t3 |
|  2 | t4 | t5 | t6 |
|  3 | t7 | t8 | t9 |

Conceptually, there is one transaction for every tick of the clock on every slot.
In practice the log will be extremely sparse.

Each slot of the log is managed by a single **sequencer**.

Transactions are executed by **partitions**, each of which manages a segment of the keyspace.

## Phase 1: Place the transaction in the log
First, we need to durably enter a transaction in any slot of the log.

1. A client submits a transaction to any sequencer.
2. The sequencer appends the transaction to its slot in the log.

## Phase 2: Shuffle transactions
Once a transaction has been durably entered in the log, it needs to be circulated to all partitions that participate in the transaction.

1. Every 10ms, each partition requests a batch of recent transactions from every sequencer.
2. Sequencers reply to each request with a micro-batch of transactions that write the keyspace of that partition.

## Phase 3: Execute transactions
Each partition maintains a buffer of pending transactions. 
The oldest transaction in the buffer is `t` and the youngest is `u`.

|Buffer| |
|-|-|
|t|Executing synchronously|
|...|...|
|u|Reading asynchronously|

1. Add a new transaction `u` to the queue.
2. Asynchronously fetch the read set of `u`, at version `t`, from remote partitions.
3. Asynchronously check if the read set of `u` conflicts with any write between `t` and `u`.
4. Remove the oldest transaction `t` from the queue.
5. Wait for the asynchronous operations initiated in (2) and (3) to complete.
6. If the transaction did not conflict, execute the transaction logic, buffering all writes.
7. If the transaction did not abort, flush writes to storage.

The gap between `t` and `u` needs to be long enough for the asynchronous operations to complete. Otherwise we will stall at step (5). However, the larger the gap, the larger the contention footprint of each transaction, because we use reads at version `t` to execute 