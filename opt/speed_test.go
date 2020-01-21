package opt

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func BenchmarkOpt(b *testing.B) {
	sql := zclient.MockZetaSql()
	store := store.Mock()
	cat := meta.New(store)
	meta.AdventureWorks(cat)
	tests := parseTestCases("./optimizer_test.toml")
	exprs := make([]OperatorExpr, len(tests))
	for i, tt := range tests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.Query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = cat.SimpleCatalog()
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		var conv converter
		exprs[i] = conv.convertAnyStmt(resp.GetResolvedStatement())
	}
	b.Run("optimize", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, e := range exprs {
				opt := New(store)
				opt.rules = optimizationRules
				opt.Optimize(e)
			}
		}
	})
}
