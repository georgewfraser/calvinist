package opt

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type convertTest struct {
	query, expect string
}

var convertTests = []struct{ query, expect string }{
	{
		query:  `select "foo" as a`,
		expect: `(LogicalProjection "foo":$query.a (LogicalGet))`,
	},
	{
		query:  `select customer_id as a from customer`,
		expect: `(LogicalProjection customer.customer_id (LogicalGet customer))`,
	},
	{
		query:  `select customer_id as a, "foo" as b from customer`,
		expect: `(LogicalProjection customer.customer_id "foo":$query.b (LogicalGet customer))`,
	},
	{
		query:  `select customer_id from customer where store_id = 1`,
		expect: `(LogicalProjection customer.customer_id (LogicalFilter (ZetaSQL:$equal customer.store_id 0x1) (LogicalGet customer)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store`,
		expect: `(LogicalProjection customer.customer_id store.store_id (LogicalInnerJoin (LogicalGet customer) (LogicalGet store)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `(LogicalProjection customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalInnerJoin (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer join store on customer.store_id = store.store_id`,
		expect: `(LogicalProjection customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalInnerJoin (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer left join store on customer.store_id = store.store_id`,
		expect: `(LogicalProjection customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalLeftJoin (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `(LogicalProjection customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalOuterJoin (LogicalGet customer) (LogicalGet store))))`,
	},
}

func TestConvert(t *testing.T) {
	sql, cleanup := zclient.MockZetaSql()
	defer cleanup()
	for _, tt := range convertTests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.SimpleCatalog = zclient.AdventureWorks()
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		expr := convertAnyStmt(resp.GetResolvedStatement())
		actual := expr.String()
		if actual != tt.expect {
			t.Errorf("convertAnyStmt:\n\tinput\t\t%s\n\texpected\t%s\n\tactual\t\t%s", tt.query, tt.expect, actual)
		}
	}
}
