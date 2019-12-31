package opt

import (
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

var sql zetasql.ZetaSqlLocalServiceClient

func TestWithSql(t *testing.T) {
	var cleanup func()
	sql, cleanup = zclient.MockZetaSql()
	defer cleanup()
	t.Run("convert", testConvert)
	t.Run("optimize", testOptimize)
	// t.Run("calcite", testCalcite)
}
