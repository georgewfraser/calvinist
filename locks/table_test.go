package locks

import (
	"testing"

	"github.com/georgewfraser/calvinist/txns"
)

func TestTable(t *testing.T) {
	var table lockTable
	a := key("a")
	x1 := txns.MockTxn("", "")
	table.add(a, x1, Read)
	if table.status(a) != Read {
		t.Fatal(table.status(a))
	}
	x2 := txns.MockTxn("", "")
	table.add(a, x2, Write)
	if table.status(a) != Read {
		t.Fatal(table.status(a))
	}
	if len(table.get(a)) != 2 {
		t.Fatal(table.get(a))
	}
	table.remove(a, x1.Number)
	if table.status(a) != Write {
		t.Fatal(table.status(a))
	}
}

func key(k string) txns.Key {
	return txns.Key{Table: 1, Key: []byte(k)}
}
