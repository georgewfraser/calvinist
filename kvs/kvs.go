package kvs

type Row struct {
	Key, Value []byte
	Modified   uint64
}

type Table interface {
	Get(key []byte, version uint64) ([]byte, uint64)
	Tail(fromKey []byte, version uint64) []Row
	Put(key, value []byte) uint64
	Delete(key []byte) uint64
}
