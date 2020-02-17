package tuple

import (
	"bytes"
	"math/big"
	"reflect"
	"testing"
	"time"
)

func TestReflectUnreflect(t *testing.T) {
	if Reflect(true).Kind != BOOL {
		t.Error()
	}
	if Reflect(int64(1)).Kind != INT64 {
		t.Error()
	}
	if Reflect(1.0).Kind != DOUBLE {
		t.Error()
	}
	if Reflect("foo").Kind != STRING {
		t.Error()
	}
	if Reflect(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)).Kind != TIMESTAMP {
		t.Error()
	}
	if Reflect([]byte{1, 2, 3}).Kind != BYTES {
		t.Error()
	}
	if Reflect([]int64{1, 2, 3}).Kind != ARRAY {
		t.Error()
	}
	if Reflect(struct{ x int64 }{1}).Kind != STRUCT {
		t.Error()
	}
}

func TestMarshalUnmarshal(t *testing.T) {
	schema := []Type{
		Type{Kind: BOOL},
		Type{Kind: INT64},
		Type{Kind: DOUBLE},
		Type{Kind: STRING},
		Type{Kind: BYTES},
		Type{Kind: DATE},
		Type{Kind: TIMESTAMP},
		Type{Kind: ENUM},
		Type{Kind: NUMERIC},
		Type{Kind: STRUCT, Struct: []Type{Type{Kind: INT64}, Type{Kind: STRING}}},
		Type{Kind: ARRAY, Array: &Type{Kind: INT64}},
		Type{Kind: ARRAY, Array: &Type{Kind: INT64}},
	}
	expect := []interface{}{
		true,
		int64(1),
		float64(1.0),
		"foo",
		[]byte("foo"),
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		int32(1),
		big.NewInt(1),
		[]interface{}{int64(1), "1"},
		[]interface{}{int64(1)},
		[]interface{}{},
	}
	for i := range schema {
		var out bytes.Buffer
		schema[i].Marshal(expect[i], &out)
		found := schema[i].Unmarshal(bytes.NewReader(out.Bytes()))
		if !reflect.DeepEqual(expect[i], found) {
			t.Errorf("%s expected: %v found: %v", schema[i].Kind.String(), expect[i], found)
		}
	}
}
