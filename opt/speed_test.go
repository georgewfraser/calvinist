package opt

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func BenchmarkOpt(b *testing.B) {
	var cleanup func()
	sql, cleanup = zclient.MockZetaSql()
	defer cleanup()
	schema, stats := AdventureWorks()
	exprs := make([]OperatorExpr, len(optTests))
	for i, tt := range optTests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		var conv converter
		exprs[i] = conv.convertAnyStmt(resp.GetResolvedStatement())
	}
	b.Run("optimize", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for i, tt := range optTests {
				var opt Optimizer
				if tt.rules != 0 {
					opt.rules = tt.rules
				} else {
					opt.rules = allRules
				}
				opt.Optimize(exprs[i], stats)
			}
		}
	})
}
