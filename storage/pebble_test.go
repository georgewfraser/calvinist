package storage

import "testing"

func TestPebble(t *testing.T) {
	db := CreateTestDb()
	k := []byte("foo")
	v := []byte("bar")
	db.Set(k, v, nil)
	vv, err := db.Get(k)
	if err != nil {
		t.Error(err)
	}
	if string(v) != string(vv) {
		t.Error(v, "!=", vv)
	}
}
