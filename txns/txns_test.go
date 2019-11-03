package txns

import (
	"bytes"
	"testing"
)

func TestWriteAB(t *testing.T) {
	rows, abort := Write0a.Execute(nil)
	if abort {
		t.Fatal("abort")
	}
	if len(rows) != 1 || rows[0].String() != "1.a = X" {
		t.Error(rows)
	}
}

func TestEncodeDecode(t *testing.T) {
	var out bytes.Buffer
	Write0a.Encode(&out)
	in := bytes.NewReader(out.Bytes())
	x, err := Decode(in)
	if err != nil {
		t.Fatal(err)
	}
	if x.Number != Write0a.Number {
		t.Error(x.Number)
	}
	if x.Contents != Write0a.Contents {
		t.Error(x.Contents)
	}
}
