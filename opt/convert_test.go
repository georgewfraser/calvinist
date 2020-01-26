package opt

import (
	"os"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
)

func TestConvert(t *testing.T) {
	store := store.Mock()
	cat := meta.AdventureWorks(store)
	out, err := os.OpenFile("./convert_test.x.toml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	for _, tt := range parseTestCases("./convert_test.toml") {
		stmt, _, err := zclient.Analyze(tt.Query, 0, cat.SimpleCatalog())
		if err != nil {
			panic(err)
		}
		expr := Convert(stmt)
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
