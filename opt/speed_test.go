package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
)

func BenchmarkOpt(b *testing.B) {
	store := store.Mock()
	cat := meta.AdventureWorks(store)
	tests := parseTestCases("./optimizer_test.toml")
	exprs := make([]OperatorExpr, len(tests))
	for i, tt := range tests {
		stmt, _, err := zclient.Analyze(tt.Query, 0, cat.SimpleCatalog())
		if err != nil {
			panic(err)
		}
		exprs[i] = Convert(stmt)
	}
	b.Run("optimize", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, e := range exprs {
				Optimize(e, cat)
			}
		}
	})
}
