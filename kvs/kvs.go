package kvs

type Row struct {
	Key, Value []byte
	Modified   uint64
}

type Table interface {
	Get(key []byte, version uint64) ([]byte, uint64)
	Range(fromKey, untilKey []byte, version uint64) []Row
	Put(key, value []byte, version uint64)
	Delete(key []byte, version uint64)
}
