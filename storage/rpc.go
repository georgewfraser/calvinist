package storage

import "github.com/georgewfraser/hobbes/txns"

// Storage provides a GoRPC-compatible wrapper around Local.
type Storage struct {
	local Local
}

// Get a key.
func (store Storage) Get(key txns.Key, reply *txns.Row) error {
	*reply = store.local.Get(key)
	return nil
}

// Scan holds the arguments to Storage.Scan.
type Scan struct {
	From, Until txns.Key
}

// Scan a range of keys.
func (store Storage) Scan(args Scan, reply *[]txns.Row) error {
	*reply = store.local.Scan(args.From, args.Until)
	return nil
}
