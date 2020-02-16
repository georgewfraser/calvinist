package tuple

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"time"
)

func (schema Schema) Marshal(tuple ...interface{}) []byte {
	if len(schema) != len(tuple) {
		panic("size of schema does not match size of tuple")
	}
	var out bytes.Buffer
	for i, c := range schema {
		if tuple[i] != nil {
			marshalKey(i, c.Type, &out)
			c.Marshal(tuple[i], &out)
		}
	}
	return out.Bytes()
}

func (schema Schema) Unmarshal(bs []byte, tuple ...interface{}) {
	in := bytes.NewReader(bs)
	for in.Len() > 0 {
		column, _ := unmarshalKey(in)
		unmarshalByReference(in, schema[column], tuple[column])
	}
}

// Split a tuple into its elements, without actually decoding each element.
func Split(bs []byte) (tuple [][]byte) {
	in := bytes.NewReader(bs)
	for in.Len() > 0 {
		column, t := unmarshalKey(in)
		value := splitValue(in, t)
		for len(tuple) < column+1 {
			tuple = append(tuple, nil)
		}
		tuple[column] = value
	}
	return
}

func marshalKey(column int, t Type, out *bytes.Buffer) {
	var buf [binary.MaxVarintLen32]byte
	if t == UNKNOWN {
		panic(t)
	}
	packed := uint64(column)<<4 | uint64(t)
	length := binary.PutUvarint(buf[:], packed)
	out.Write(buf[:length])
}

func unmarshalKey(in *bytes.Reader) (column int, t Type) {
	packed, err := binary.ReadUvarint(in)
	if err != nil {
		panic(err)
	}
	column = int(packed >> 4)
	t = Type(packed & 0b1111)
	if t == UNKNOWN {
		panic(t)
	}
	return
}

func (c Column) Marshal(value interface{}, out *bytes.Buffer) {
	switch c.Type {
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
		bs := c.Struct.Marshal(value.([]interface{})...)
		writeBytes(out, bs)
	case ARRAY:
		var temp bytes.Buffer
		for _, el := range value.([]interface{}) {
			c.Array.Marshal(el, &temp)
		}
		writeBytes(out, temp.Bytes())
	default:
		panic(c.Type)
	}
}

func (c Column) Unmarshal(in *bytes.Reader) interface{} {
	switch c.Type {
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
		return &value
	case STRING:
		return string(readBytes(in))
	case BYTES:
		return readBytes(in)
	case STRUCT:
		return unmarshalStruct(readBytes(in), c.Struct)
	case ARRAY:
		return unmarshalArray(readBytes(in), *c.Array)
	default:
		panic(c.Type)
	}
}

func unmarshalByReference(in *bytes.Reader, column Column, ref interface{}) {
	switch column.Type {
	case INT64:
		*ref.(*int64) = readInt(in)
	case BOOL:
		binary.Read(in, binary.LittleEndian, ref.(*bool))
	case DOUBLE:
		binary.Read(in, binary.LittleEndian, ref.(*float64))
	case ENUM:
		binary.Read(in, binary.LittleEndian, ref.(*int32))
	case NUMERIC:
		ref.(*big.Int).Set(decodeInt128(readIntBytes(in)).bigInt())
	case DATE, TIMESTAMP:
		ref.(*time.Time).UnmarshalBinary(readBytes(in))
	case STRING:
		*ref.(*string) = string(readBytes(in))
	case BYTES:
		*ref.(*[]byte) = readBytes(in)
	case STRUCT:
		*ref.(*[]interface{}) = unmarshalStruct(readBytes(in), column.Struct)
	case ARRAY:
		*ref.(*[]interface{}) = unmarshalArray(readBytes(in), *column.Array)
	default:
		panic(column.Type)
	}
}

func unmarshalStruct(bs []byte, schema Schema) []interface{} {
	in := bytes.NewReader(bs)
	fields := make([]interface{}, len(schema))
	for in.Len() > 0 {
		i, _ := unmarshalKey(in)
		fields[i] = schema[i].Unmarshal(in)
	}
	return fields
}

func unmarshalArray(bs []byte, el Column) []interface{} {
	in := bytes.NewReader(bs)
	array := make([]interface{}, 0)
	for in.Len() > 0 {
		array = append(array, el.Unmarshal(in))
	}
	return array
}

func splitValue(in *bytes.Reader, t Type) []byte {
	switch t {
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
		panic(t)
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
