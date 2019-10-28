package storage

import (
	"fmt"
	"testing"
)

func TestFormatKey(t *testing.T) {
	key := Key{
		Table: 1,
		Key:   []byte("foo"),
	}
	encode := key.Encode()
	text := fmt.Sprintf("%s", FormatKey(encode))
	if text != "1.foo" {
		t.Error(text)
	}
}
