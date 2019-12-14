package storage

import (
	"net/rpc"

	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/txns"
)

// Global represents a global, low-isolation view of the database.
type Global [globals.Partitions]*rpc.Client

// Get a single row from a local or remote partition.
func (g Global) Get(key txns.Key) txns.Row {
	var reply *txns.Row
	part := key.Partition()
	err := g[part].Call("Storage.Get", key, &reply)
	if err != nil {
		panic(err)
	}
	return *reply
}

// Scan a range of rows across all partitions.
func (g Global) Scan(from, until txns.Key) []txns.Row {
	reply := make(chan []txns.Row)
	for _, part := range g {
		go scanAsync(part, from, until, reply)
	}
	var all []txns.Row
	for range g {
		all = append(all, <-reply...)
	}
	txns.SortRows(all)
	return all
}

func scanAsync(part *rpc.Client, from, until txns.Key, reply chan []txns.Row) {
	var rows []txns.Row
	err := part.Call("Storage.Scan", ScanArgs{from, until}, &rows)
	if err != nil {
		panic(err)
	}
	reply <- rows
}
