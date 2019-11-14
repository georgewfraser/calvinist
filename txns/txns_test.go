package txns

import (
	"bytes"
	"testing"
)

func TestWriteAB(t *testing.T) {
	txnA := Write0a()
	rows, abort := txnA.Execute(nil)
	if abort {
		t.Fatal("abort")
	}
	if len(rows) != 1 || rows[0].String() != "1.a = X" {
		t.Error(rows)
	}
}

func TestEncodeDecode(t *testing.T) {
	var out bytes.Buffer
	txnA := Write0a()
	txnA.Encode(&out)
	in := bytes.NewReader(out.Bytes())
	x, err := Decode(in)
	if err != nil {
		t.Fatal(err)
	}
	if x.Number != txnA.Number {
		t.Error(x.Number)
	}
	if x.Contents != txnA.Contents {
		t.Error(x.Contents)
	}
}
