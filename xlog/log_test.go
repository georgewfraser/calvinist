package xlog

import (
	"os"
	"testing"

	"github.com/georgewfraser/calvinist/txns"
)

func TestWriteRead(t *testing.T) {
	dir := "../.xlog"
	defer os.RemoveAll(dir)
	xs := Open(dir)
	for i := 0; i < 10; i++ {
		var x txns.Txn
		x.Number = int64(i)
		x.Contents = "foo"
		xs.Append(&x)
	}
	xs.Sync()
	scan := xs.Scan(0, 10)
	if len(scan) != 10 {
		t.Fatal(len(scan))
	}
	for i, x := range scan {
		if x.Number != int64(i) {
			t.Errorf("%v is not transaction %d", x, i)
		}
		if x.Contents != "foo" {
			t.Error(x.Contents)
		}
	}
}
