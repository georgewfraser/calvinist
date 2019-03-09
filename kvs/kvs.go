package kvs

type Store interface {
	Table(namespace, table string) Table
}

type Row struct {
	Key, Value []byte
}

type Table interface {
	Get(key, value []byte, version int64)
	Tail(fromKey []byte) []Row
	Put(key, value []byte) int64
	Delete(key []byte)
}
