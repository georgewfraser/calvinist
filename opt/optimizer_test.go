package opt

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

var optTests = []struct{ query, expect string }{
	{
		query:  `select "foo" as a`,
		expect: `(Project "foo":$query.a (TableFreeScan))`,
	},
	{
		query:  `select customer_id from customer`,
		expect: `(Project customer.customer_id (SeqScan customer))`,
	},
	{
		query:  `select customer_id from customer where store_id = 1`,
		expect: `(Project customer.customer_id (Filter (ZetaSQL:$equal customer.store_id 1) (SeqScan customer)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store`,
		expect: `(Project customer.customer_id store.store_id (NestedLoop LogicalInnerJoinType (SeqScan customer) (SeqScan customer)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `(Project customer.customer_id store.store_id (Filter (ZetaSQL:$equal customer.store_id store.store_id) (NestedLoop LogicalInnerJoinType (SeqScan customer) (SeqScan customer))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `(Project customer.customer_id store.store_id (Filter (ZetaSQL:$equal customer.store_id store.store_id) (NestedLoop LogicalOuterJoinType (SeqScan customer) (SeqScan customer))))`,
	},
	{
		query:  `select customer_id from customer limit 100 offset 10`,
		expect: `(Limit 100 10 (Project customer.customer_id (SeqScan customer)))`,
	},
	{
		query:  `select customer_id from customer order by modified_date`,
		expect: `(Project customer.customer_id (Sort customer.modified_date (SeqScan customer)))`,
	},
	{
		query:  `select store_id from customer group by 1`,
		expect: `(Project $groupby.store_id (Aggregate customer.store_id:$groupby.store_id (SeqScan customer)))`,
	},
	{
		query:  `select first_name from person where person_id in (select person_id from customer)`,
		expect: `(Project person.first_name (Filter (In person.person_id [] (LogicalProject customer.person_id (LogicalGet customer))) (SeqScan person)))`,
	},
}

func TestImplementationRules(t *testing.T) {
	sql, cleanup := zclient.MockZetaSql()
	defer cleanup()
	for _, tt := range optTests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.SimpleCatalog = zclient.AdventureWorks()
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		var conv Converter
		expr := conv.convertAnyStmt(resp.GetResolvedStatement())
		var opt Optimizer
		opt.rules = physicalRules
		optimized, _ := opt.optimize(expr)
		actual := optimized.String()
		if actual != tt.expect {
			t.Errorf("optimize:\n\tinput\t\t%s\n\texpected\t%s\n\tactual\t\t%s", tt.query, tt.expect, actual)
		}
	}
}
