package storage

import "github.com/georgewfraser/hobbes/txns"

// Storage provides a GoRPC-compatible wrapper around Local.
type Storage struct {
	local Local
}

// Get a key.
func (s Storage) Get(key txns.Key, reply *txns.Row) error {
	*reply = s.local.Get(key)
	return nil
}

// Scan holds the arguments to Storage.Scan.
type Scan struct {
	From, Until txns.Key
}

// Scan a range of keys.
func (s Storage) Scan(args Scan, reply *[]txns.Row) error {
	*reply = s.local.Scan(args.From, args.Until)
	return nil
}
