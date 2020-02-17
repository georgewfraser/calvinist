package tuple

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"time"
)

func (c Type) Marshal(value interface{}, out *bytes.Buffer) {
	switch c.Kind {
	case INT64:
		out.Write(writeInt(value.(int64)))
	case BOOL, DOUBLE, ENUM:
		binary.Write(out, binary.LittleEndian, value)
	case NUMERIC:
		out.Write(bigInt128(value.(*big.Int)).encode())
	case DATE, TIMESTAMP:
		bs, _ := value.(time.Time).MarshalBinary()
		writeBytes(out, bs)
	case STRING:
		bs := []byte(value.(string))
		writeBytes(out, bs)
	case BYTES:
		bs := value.([]byte)
		writeBytes(out, bs)
	case STRUCT:
		writeBytes(out, marshalStruct(value.([]interface{}), c.Struct))
	case ARRAY:
		writeBytes(out, marshalArray(value.([]interface{}), *c.Array))
	default:
		panic(c.Kind)
	}
}

func (c Type) Unmarshal(in *bytes.Reader) interface{} {
	switch c.Kind {
	case INT64:
		return readInt(in)
	case BOOL:
		var value bool
		binary.Read(in, binary.LittleEndian, &value)
		return value
	case DOUBLE:
		var value float64
		binary.Read(in, binary.LittleEndian, &value)
		return value
	case ENUM:
		var value int32
		binary.Read(in, binary.LittleEndian, &value)
		return value
	case NUMERIC:
		return decodeInt128(readIntBytes(in)).bigInt()
	case DATE, TIMESTAMP:
		var value time.Time
		value.UnmarshalBinary(readBytes(in))
		return value
	case STRING:
		return string(readBytes(in))
	case BYTES:
		return readBytes(in)
	case STRUCT:
		return unmarshalStruct(readBytes(in), c.Struct)
	case ARRAY:
		return unmarshalArray(readBytes(in), *c.Array)
	default:
		panic(c.Kind)
	}
}

func (c Type) unmarshalByReference(in *bytes.Reader, value interface{}) {
	switch c.Kind {
	case INT64:
		*value.(*int64) = readInt(in)
	case BOOL:
		binary.Read(in, binary.LittleEndian, value.(*bool))
	case DOUBLE:
		binary.Read(in, binary.LittleEndian, value.(*float64))
	case ENUM:
		binary.Read(in, binary.LittleEndian, value.(*int32))
	case NUMERIC:
		value.(*big.Int).Set(decodeInt128(readIntBytes(in)).bigInt())
	case DATE, TIMESTAMP:
		value.(*time.Time).UnmarshalBinary(readBytes(in))
	case STRING:
		*value.(*string) = string(readBytes(in))
	case BYTES:
		*value.(*[]byte) = readBytes(in)
	case STRUCT:
		*value.(*[]interface{}) = unmarshalStruct(readBytes(in), c.Struct)
	case ARRAY:
		*value.(*[]interface{}) = unmarshalArray(readBytes(in), *c.Array)
	default:
		panic(c.Kind)
	}
}

func marshalStruct(value []interface{}, schema []Type) []byte {
	var out bytes.Buffer
	for i := range value {
		MarshalKey(i, &out)
		schema[i].Marshal(value[i], &out)
	}
	return out.Bytes()
}

func unmarshalStruct(bs []byte, schema []Type) []interface{} {
	in := bytes.NewReader(bs)
	fields := make([]interface{}, len(schema))
	for in.Len() > 0 {
		i := UnmarshalKey(in)
		fields[i] = schema[i].Unmarshal(in)
	}
	return fields
}

func marshalArray(value []interface{}, schema Type) []byte {
	var out bytes.Buffer
	for i := range value {
		schema.Marshal(value[i], &out)
	}
	return out.Bytes()
}

func unmarshalArray(bs []byte, schema Type) []interface{} {
	in := bytes.NewReader(bs)
	array := make([]interface{}, 0)
	for in.Len() > 0 {
		array = append(array, schema.Unmarshal(in))
	}
	return array
}

func (c Type) UnmarshalBytes(in *bytes.Reader) []byte {
	switch c.Kind {
	case INT64, NUMERIC:
		return readIntBytes(in)
	case DOUBLE:
		bs := make([]byte, 8)
		in.Read(bs)
		return bs
	case BOOL:
		bs := make([]byte, 1)
		in.Read(bs)
		return bs
	case ENUM:
		bs := make([]byte, 4)
		in.Read(bs)
		return bs
	case DATE, TIMESTAMP, STRING, BYTES, STRUCT, ARRAY:
		return readBytes(in)
	default:
		panic(c.Kind)
	}
}

func writeBytes(out *bytes.Buffer, bs []byte) {
	err := binary.Write(out, binary.LittleEndian, int32(len(bs)))
	if err != nil {
		panic(err)
	}
	n, err := out.Write(bs)
	if err != nil {
		panic(err)
	}
	if n != len(bs) {
		panic(n)
	}
}

func readBytes(in *bytes.Reader) []byte {
	var length int32
	binary.Read(in, binary.LittleEndian, &length)
	bs := make([]byte, length)
	if length == 0 {
		return bs
	}
	n, err := in.Read(bs)
	if err != nil {
		panic(err)
	}
	if int32(n) != length {
		panic(n)
	}
	return bs
}

func MarshalKey(column int, out *bytes.Buffer) {
	binary.Write(out, binary.LittleEndian, uint32(column))
}

func UnmarshalKey(in *bytes.Reader) int {
	var column uint32
	binary.Read(in, binary.LittleEndian, &column)
	return int(column)
}
