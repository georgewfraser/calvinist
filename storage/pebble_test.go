package storage

import (
	"testing"

	"github.com/georgewfraser/hobbes/config"
)

func TestPebble(t *testing.T) {
	k := []byte("foo")
	v := []byte("bar")
	config.Default.Store.Set(k, v, nil)
	vv, err := config.Default.Store.Get(k)
	if err != nil {
		t.Error(err)
	}
	if string(v) != string(vv) {
		t.Error(v, "!=", vv)
	}
}
