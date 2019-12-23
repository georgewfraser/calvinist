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
		expect: `(LogicalProjection [$query.a] [foo $query.a] (LogicalGet))`,
	},
	{
		query:  `select customer_id as a from customer`,
		expect: `(LogicalProjection [customer.customer_id] [] (LogicalGet customer))`,
	},
	{
		query:  `select customer_id as a, "foo" as b from customer`,
		expect: `(LogicalProjection [customer.customer_id $query.b] [foo $query.b] (LogicalGet customer))`,
	},
	{
		query:  `select customer_id from customer where store_id = 1`,
		expect: `(LogicalProjection [customer.customer_id] [] (LogicalFilter (CallScalarFn ZetaSQL:$equal (Column customer.store_id) 1) (LogicalGet customer)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store`,
		expect: `(LogicalProjection [customer.customer_id store.store_id] [] (LogicalInnerJoin (LogicalGet customer) (LogicalGet store)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `(LogicalProjection [customer.customer_id store.store_id] [] (LogicalFilter (CallScalarFn ZetaSQL:$equal (Column customer.store_id) (Column store.store_id)) (LogicalInnerJoin (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer join store on customer.store_id = store.store_id`,
		expect: `(LogicalProjection [customer.customer_id store.store_id] [] (LogicalFilter (CallScalarFn ZetaSQL:$equal (Column customer.store_id) (Column store.store_id)) (LogicalInnerJoin (LogicalGet customer) (LogicalGet store))))`,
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
		if expr.String() != tt.expect {
			t.Errorf("convertAnyStmt(%s):\n\texpected\t%s\n\tactual\t\t%s", tt.query, tt.expect, expr.String())
		}
	}
}
