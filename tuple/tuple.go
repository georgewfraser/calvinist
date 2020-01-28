package tuple

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"time"

	"github.com/georgewfraser/calvinist/meta"
)

func UnmarshalValue(in *bytes.Reader, as meta.Type) interface{} {
	switch as {
	case meta.INT64:
		var cell int64
		binary.Read(in, binary.LittleEndian, &cell)
		return cell
	case meta.BOOL:
		var cell bool
		binary.Read(in, binary.LittleEndian, &cell)
		return cell
	case meta.DOUBLE:
		var cell float64
		binary.Read(in, binary.LittleEndian, &cell)
		return cell
	case meta.ENUM:
		var cell int32
		binary.Read(in, binary.LittleEndian, &cell)
		return cell
	case meta.NUMERIC:
		var cell big.Int
		new(big.Int).SetBytes(readBytes(in))
		return &cell
	case meta.DATE, meta.TIMESTAMP:
		var cell time.Time
		cell.UnmarshalBinary(readBytes(in))
		return cell
	case meta.STRING:
		cell := string(readBytes(in))
		return cell
	case meta.BYTES:
		cell := readBytes(in)
		return cell
	case meta.ARRAY:
		panic("TODO")
	case meta.STRUCT:
		panic("TODO")
	case meta.PROTO:
		panic("TODO")
	default:
		panic(as)
	}
}

func MarshalValue(value interface{}, as meta.Type, out *bytes.Buffer) {
	// TODO deal with nulls somehow
	switch as {
	case meta.INT64, meta.BOOL, meta.DOUBLE, meta.ENUM:
		binary.Write(out, binary.LittleEndian, value)
	case meta.NUMERIC:
		bs := value.(*big.Int).Bytes()
		writeBytes(out, bs)
	case meta.DATE, meta.TIMESTAMP:
		bs, _ := value.(time.Time).MarshalBinary()
		writeBytes(out, bs)
	case meta.STRING:
		bs := []byte(value.(string))
		writeBytes(out, bs)
	case meta.BYTES:
		bs := value.([]byte)
		writeBytes(out, bs)
	case meta.ARRAY:
		panic("TODO")
	case meta.STRUCT:
		panic("TODO")
	case meta.PROTO:
		panic("TODO")
	default:
		panic(as)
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
	n, err := in.Read(bs)
	if err != nil {
		panic(err)
	}
	if int32(n) != length {
		panic(n)
	}
	return bs
}
