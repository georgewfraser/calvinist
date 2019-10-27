We'd like to perform multi-key transactions using deterministic execution of a global, partitioned log:

|  Time / Partition | a | b | c |
| --- | --- | --- | --- |
|  1 | t1 | t2 | t3 |
|  2 | t4 | t5 | t6 |
|  3 | t7 | t8 | t9 |

Conceptually, there is one transaction for every tick of the clock on every partition.
In practice the log will be extremely sparse.

Each partition manages a disjoint **segment** of the keyspace.

## Phase 1: Place the transaction in the log
First, we need to durably enter a transaction in any partition of the log.

1. A client submits a transaction to any partition.
2. The partition assigns a transaction number.
3. Every 10ms, each partition stores a batch of recent transactions in etcd.

## Phase 2: Shuffle transactions
Once a transaction has been durably entered in the log, it needs to be circulated to all partitions that participate in the transaction.

1. Every 10ms, each partition requests, from every other partition, every transaction touching one segment of the keyspace.

## Phase 3: Execute transactions
Each partition maintains a buffer of pending transactions. 
The oldest transaction in the buffer is `t` and the youngest is `v`.

|Buffer| |
|-|-|
|t|Checking for conflicts|
|...|...|
|u|Executing|
|...|...|
|v|Reading|

1. Add a new transaction `v` to the queue.
2. Asynchronously fetch the read set of `v`, at version `u`, from remote partitions.
3. Wait for all remove reads for `u` to arrive.
4. Execute `u`, buffering all writes.
5. Asynchronously ask every partition if:
    - The read set of `u` conflicts with any write between `v` and `u`.
    - `u` aborted.
6. Wait for the conflict-abort-checks for transaction `t` to arrive.
7. If `t` did not conflict, execute the transaction logic, buffering all writes.
7. If the transaction did not abort, flush writes to storage.

The gap between `t` and `u` needs to be long enough for the asynchronous operations to complete. Otherwise we will stall at step (5). However, the larger the gap, the larger the contention footprint of each transaction, because we use reads at version `t` to execute transaction `u`.