package storage

import "github.com/georgewfraser/hobbes/txns"

// newRemote connects to a remote store that was created using NewLocal.
func newRemote(dir string, partition int) txns.Reader {
	return NewLocal(dir, partition)
}
