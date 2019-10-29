package storage

import (
	"reflect"
	"testing"
)

func TestEncodeDecodeKey(t *testing.T) {
	before := Key{
		Table: 1,
		Key:   []byte("foo"),
	}
	after := DecodeKey(before.Encode())
	if !reflect.DeepEqual(before, after) {
		t.Errorf("%v", after)
	}
}

func TestEncodeDecodeValue(t *testing.T) {
	before := Value{
		SharedLocks:    1,
		ExclusiveLocks: 2,
		Value:          []byte("foo"),
	}
	after := DecodeValue(before.Encode())
	if !reflect.DeepEqual(before, after) {
		t.Errorf("%v", after)
	}
}

func TestString(t *testing.T) {
	key := Key{
		Table: 1,
		Key:   []byte("foo"),
	}
	if key.String() != "1.foo" {
		t.Error(key.String())
	}
	value := Value{
		SharedLocks:    1,
		ExclusiveLocks: 2,
		Value:          []byte("foo"),
	}
	if value.String() != "foo" {
		t.Error(value.String())
	}
}
