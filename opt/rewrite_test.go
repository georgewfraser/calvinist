package opt

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func TestRewrite(t *testing.T) {
	sql := zclient.MockZetaSql()
	schema, _ := meta.AdventureWorks()
	out, err := os.OpenFile("./rewrite_test.x.toml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	for _, tt := range parseTestCases("./rewrite_test.toml") {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.Query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		expr := Convert(resp.GetResolvedStatement())
		var topDown rewrite
		topDown.rules = topDownRules
		expr = topDown.topDownRewrite(topDown.ss.newGroup(expr))
		var bottomUp rewrite
		bottomUp.rules = bottomUpRules
		expr = bottomUp.bottomUpRewrite(bottomUp.ss.newGroup(expr))
		var s strings.Builder
		expr.explain(0, &s)
		expect := strings.TrimSpace(tt.Expect)
		actual := strings.TrimSpace(s.String())
		if expect != actual {
			t.Error(tt.Query, "\n", actual)
		}
		out.WriteString(testCase{tt.Query, actual}.String())
		out.WriteString("\n")
	}
}
