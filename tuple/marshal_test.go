package tuple

import (
	"bytes"
	"encoding/binary"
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

func TestUnmarshal(t *testing.T) {
	marshal := []byte{0x6, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x80, 0x9d, 0x1, 0x8, 0x0, 0x0, 0x0, 0x45, 0x6e, 0x67, 0x69, 0x6e, 0x65, 0x65, 0x72, 0xf, 0x0, 0x0, 0x0, 0x1, 0x0, 0x0, 0x0, 0xe, 0x94, 0x10, 0x72, 0x80, 0x0, 0x0, 0x0, 0x0, 0xff, 0xff}
	in := bytes.NewReader(marshal)
	var table int64
	binary.Read(in, binary.LittleEndian, &table)
	t.Log(table)
	typeEmpNo := Type{Kind: INT64}
	typeTitle := Type{Kind: STRING}
	typeFromDate := Type{Kind: DATE}
	empNo := typeEmpNo.Unmarshal(in)
	t.Log(empNo)
	title := typeTitle.Unmarshal(in)
	t.Log(title)
	fromDate := typeFromDate.Unmarshal(in)
	t.Log(fromDate)
}
