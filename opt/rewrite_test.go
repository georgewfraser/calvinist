package opt

import (
	"context"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

var rewriteTests = []struct {
	query, expect string
}{
	{
		query: `select 1 from person where exists (select 1 from customer where customer.person_id = person.person_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$exists
						LogicalJoin MarkJoinType (ZetaSQL:$equal customer.person_id person.person_id)
							LogicalProject customer.person_id 1:$expr_subquery.$col1
								LogicalGet customer
							LogicalGet person`,
	},
}

func TestRewrite(t *testing.T) {
	sql := zclient.MockZetaSql()
	schema, _ := AdventureWorks()
	only := false
	for _, tt := range rewriteTests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		var opt bottomUpRewrite
		opt.rules = decorrelateRules
		opt.goal = func(expr OperatorExpr) bool {
			return !expr.correlated()
		}
		expr := Convert(resp.GetResolvedStatement())
		opt.ss.root = opt.ss.newGroup(expr).parent
		opt.rewriteGroup(opt.ss.root)
		optimized, _ := opt.ss.winner(opt.ss.root)
		var s strings.Builder
		optimized.explain(&opt.ss, 2, &s)
		actual := s.String()
		tt.expect = strings.ReplaceAll(tt.expect, "\n", "\n")
		actual = strings.ReplaceAll(actual, "\n", "\n\t\t")
		tt.expect = strings.ReplaceAll(tt.expect, "\r", "")
		actual = strings.ReplaceAll(actual, "\r", "")
		tt.expect = strings.TrimSpace(tt.expect)
		actual = strings.TrimSpace(actual)
		if tt.expect != actual {
			t.Errorf("optimize:\n\tinput:\t\t%s\n\texpected:\t%s\n\tactual:\t\t%s", tt.query, tt.expect, actual)
		}
	}
	if only {
		t.Error("not all tests were run")
	}
}
