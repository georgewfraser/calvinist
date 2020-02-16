package tuple

import (
	"math/big"
	"reflect"
	"testing"
	"time"
)

func TestReflectUnreflect(t *testing.T) {
	if Reflect(true).Type != BOOL {
		t.Error()
	}
	if Reflect(int64(1)).Type != INT64 {
		t.Error()
	}
	if Reflect(1.0).Type != DOUBLE {
		t.Error()
	}
	if Reflect("foo").Type != STRING {
		t.Error()
	}
	if Reflect(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)).Type != TIMESTAMP {
		t.Error()
	}
	if Reflect([]byte{1, 2, 3}).Type != BYTES {
		t.Error()
	}
	if Reflect([]int64{1, 2, 3}).Type != ARRAY {
		t.Error()
	}
	if Reflect(struct{ x int64 }{1}).Type != STRUCT {
		t.Error()
	}
}

func TestMarshalUnmarshal(t *testing.T) {
	schema := Schema{
		Column{Type: BOOL},
		Column{Type: INT64},
		Column{Type: DOUBLE},
		Column{Type: STRING},
		Column{Type: BYTES},
		Column{Type: DATE},
		Column{Type: TIMESTAMP},
		Column{Type: ENUM},
		Column{Type: NUMERIC},
		Column{Type: STRUCT, Struct: Schema{Column{Type: INT64}, Column{Type: STRING}}},
		Column{Type: ARRAY, Array: &Column{Type: INT64}},
		Column{Type: ARRAY, Array: &Column{Type: INT64}},
	}
	tuple := []interface{}{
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
	bs := schema.Marshal(tuple...)
	var reply struct {
		aBool       bool
		aInt        int64
		aFloat      float64
		aString     string
		aBytes      []byte
		aDate       time.Time
		aTime       time.Time
		aEnum       int32
		aNumeric    big.Int
		aStruct     []interface{}
		aArray      []interface{}
		aEmptyArray []interface{}
	}
	schema.Unmarshal(bs,
		&reply.aBool,
		&reply.aInt,
		&reply.aFloat,
		&reply.aString,
		&reply.aBytes,
		&reply.aDate,
		&reply.aTime,
		&reply.aEnum,
		&reply.aNumeric,
		&reply.aStruct,
		&reply.aArray,
		&reply.aEmptyArray,
	)
	found := []interface{}{
		reply.aBool,
		reply.aInt,
		reply.aFloat,
		reply.aString,
		reply.aBytes,
		reply.aDate,
		reply.aTime,
		reply.aEnum,
		&reply.aNumeric,
		reply.aStruct,
		reply.aArray,
		reply.aEmptyArray,
	}
	for i := range schema {
		if !reflect.DeepEqual(tuple[i], found[i]) {
			t.Errorf("%s expected: %v found: %v", schema[i].Type.String(), tuple[i], found[i])
		}
	}
}

func TestUnmarshalPointer(t *testing.T) {
	schema := Schema{
		Column{Type: BOOL},
		Column{Type: INT64},
		Column{Type: DOUBLE},
		Column{Type: STRING},
		Column{Type: BYTES},
		Column{Type: DATE},
		Column{Type: TIMESTAMP},
		Column{Type: ENUM},
		Column{Type: NUMERIC},
		Column{Type: STRUCT, Struct: Schema{Column{Type: INT64}, Column{Type: STRING}}},
		Column{Type: ARRAY, Array: &Column{Type: INT64}},
	}
	type example struct {
		aBool    bool
		aInt     int64
		aFloat   float64
		aString  string
		aBytes   []byte
		aDate    time.Time
		aTime    time.Time
		aEnum    int32
		aNumeric big.Int
		aStruct  []interface{}
		aArray   []interface{}
	}
	expect := example{
		true,
		int64(1),
		float64(1.0),
		"foo",
		[]byte("foo"),
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		int32(1),
		*big.NewInt(1),
		[]interface{}{int64(1), "1"},
		[]interface{}{int64(1)},
	}
	bs := schema.Marshal(
		expect.aBool,
		expect.aInt,
		expect.aFloat,
		expect.aString,
		expect.aBytes,
		expect.aDate,
		expect.aTime,
		expect.aEnum,
		&expect.aNumeric,
		expect.aStruct,
		expect.aArray,
	)
	var found example
	schema.Unmarshal(bs,
		&found.aBool,
		&found.aInt,
		&found.aFloat,
		&found.aString,
		&found.aBytes,
		&found.aDate,
		&found.aTime,
		&found.aEnum,
		&found.aNumeric,
		&found.aStruct,
		&found.aArray,
	)
	if !reflect.DeepEqual(expect, found) {
		t.Errorf("%v", found)
	}
}

func TestSplit(t *testing.T) {
	schema := Schema{
		Column{Type: BOOL},
		Column{Type: INT64},
		Column{Type: DOUBLE},
		Column{Type: STRING},
		Column{Type: BYTES},
		Column{Type: DATE},
		Column{Type: TIMESTAMP},
		Column{Type: ENUM},
		Column{Type: NUMERIC},
		Column{Type: STRUCT, Struct: Schema{Column{Type: INT64}, Column{Type: STRING}}},
		Column{Type: ARRAY, Array: &Column{Type: INT64}},
	}
	bs := schema.Marshal(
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
	)
	tuple := Split(bs)
	if len(tuple) != 11 {
		t.Error(tuple)
	}
}
