package storage

import (
	"fmt"
	"testing"
)

func TestFormatKey(t *testing.T) {
	key := Key{
		Table:    1,
		Key:      []byte("foo"),
		Modified: 100,
	}
	encode := key.Encode()
	text := fmt.Sprintf("%s", FormatKey(encode))
	if text != "1.foo@100" {
		t.Error(text)
	}
}
