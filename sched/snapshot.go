package sched

import "github.com/georgewfraser/calvinist/txns"

type snapshot []txns.Row

func (xs snapshot) Get(k txns.Key) txns.Row {
	for _, x := range xs {
		if x.Key.Equal(k) {
			return x
		}
	}
	return txns.NotFound
}

func (xs snapshot) Scan(from, until txns.Key) []txns.Row {
	var found []txns.Row
	for _, x := range xs {
		if x.Between(from, until) {
			found = append(found, x)
		}
	}
	return found
}
