package opt

import (
	"os"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
)

func TestRewrite(t *testing.T) {
	store := store.Mock()
	cat := meta.AdventureWorks(store)
	out, err := os.OpenFile("./rewrite_test.x.toml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	for _, tt := range parseTestCases("./rewrite_test.toml") {
		stmt, _, err := zclient.Analyze(tt.Query, 0, cat.SimpleCatalog())
		if err != nil {
			panic(err)
		}
		expr := Convert(stmt)
		var topDown rewrite
		topDown.rules = topDownRules
		topDown.ss.cat = cat
		expr = topDown.topDownRewrite(topDown.ss.newGroup(expr))
		var bottomUp rewrite
		bottomUp.rules = bottomUpRules
		bottomUp.ss.cat = cat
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
