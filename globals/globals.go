package globals

// DefaultPort is the port that the Hobbes RPC service listens on.
const DefaultPort = 1588

// P is the number of partitions in the cluster.
const P = 4

// Concurrency is the number of concurrent transactions executing per partition.
const Concurrency = 100
