package kvs

type Row struct {
	Key      []byte
	Modified int64
	Value    []byte
}

type Table interface {
	Get(key []byte, version int64) Row
	Range(fromKey, untilKey []byte, version int64) []Row
	Put(key, value []byte, version int64)
	PutAsync(key, value []byte, version int64)
	Delete(key []byte, version int64)
}
