package meta

import (
	"github.com/georgewfraser/calvinist/zetasql"
)

type Catalog struct{}

func (cat Catalog) Table(name *zetasql.TableRefProto) int {
	panic("TODO")
}

func (cat Catalog) Column(name *zetasql.ResolvedColumnProto) int {
	panic("TODO")
}

func (cat Catalog) Index(name *zetasql.ResolvedColumnProto) int {
	panic("TODO")
}

func Key(table int, value interface{}) []byte {
	panic("TODO")
}
