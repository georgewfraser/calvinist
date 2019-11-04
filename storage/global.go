package storage

import (
	"github.com/georgewfraser/hobbes/txns"
)

type global struct {
	parts []txns.Reader
}

// NewLowIsolationReader creates a low-isolation global view of the database.
// It reads locally from one partition and via gorpc for all others.
// It provides 'read uncommitted' isolation level, AKA no isolation.
func NewLowIsolationReader(parts []txns.Reader) txns.Reader {
	return global{parts}
}

func (g global) Get(key txns.Key) txns.Row {
	p := key.Partition(len(g.parts))
	return g.parts[p].Get(key)
}

func (g global) Scan(from, until txns.Key) []txns.Row {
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
