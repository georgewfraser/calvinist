package opt

import (
	"os"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
)

func TestOptimize(t *testing.T) {
	store := store.Mock()
	cat := meta.AdventureWorks(store)
	out, err := os.OpenFile("./optimizer_test.x.toml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	for _, tt := range parseTestCases("./optimizer_test.toml") {
		stmt, _, err := zclient.Analyze(tt.Query, 0, cat.SimpleCatalog())
		if err != nil {
			panic(err)
		}
		optimized, _ := Optimize(Convert(stmt), cat)
		var s strings.Builder
		optimized.explain(0, &s)
		expect := strings.TrimSpace(tt.Expect)
		actual := strings.TrimSpace(s.String())
		if expect != actual {
			t.Error(tt.Query, "\n", actual)
		}
		out.WriteString(testCase{tt.Query, actual}.String())
		out.WriteString("\n")
	}
}
