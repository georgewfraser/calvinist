package tuple

import (
	"bytes"
	"math/big"
	"reflect"
	"testing"
	"time"
)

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
		marshal := out.Bytes()
		foundValue := schema[i].Unmarshal(bytes.NewReader(marshal))
		if !reflect.DeepEqual(expect[i], foundValue) {
			t.Errorf("%s expected: %v found: %v", schema[i].Kind.String(), expect[i], foundValue)
		}
		foundBytes := schema[i].UnmarshalBytes(bytes.NewReader(marshal))
		if !bytes.HasSuffix(marshal, foundBytes) {
			t.Errorf("%s expected: %b found: %b", schema[i].Kind.String(), marshal, foundBytes)
		}
	}
}
