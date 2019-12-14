package storage

import (
	"github.com/georgewfraser/hobbes/globals"
	"github.com/georgewfraser/hobbes/txns"
)

// Global provides a low-isolation global view of the database.
// It reads locally from one partition and via gorpc for all others.
// It provides 'read uncommitted' isolation level, AKA no isolation.
type Global struct {
	parts [globals.Partitions]txns.Reader
}

// NewGlobal creates a new global, low-isolation view of the database.
func NewGlobal(parts [globals.Partitions]txns.Reader) Global {
	return Global{parts}
}

// Get a single row from a local or remote partition.
func (g Global) Get(key txns.Key) txns.Row {
	p := key.Partition()
	return g.parts[p].Get(key)
}

// Scan a range of rows across all partitions.
func (g Global) Scan(from, until txns.Key) []txns.Row {
	reply := make(chan []txns.Row)
	for _, p := range g.parts {
		go scanAsync(p, from, until, reply)
	}
	var all []txns.Row
	for range g.parts {
		all = append(all, <-reply...)
	}
	txns.SortRows(all)
	return all
}

func scanAsync(part txns.Reader, from, until txns.Key, reply chan []txns.Row) {
	reply <- part.Scan(from, until)
}
