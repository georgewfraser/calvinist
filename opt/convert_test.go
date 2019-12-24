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
		expect: `(LogicalProjection customer.customer_id (LogicalFilter (ZetaSQL:$equal customer.store_id 1) (LogicalGet customer)))`,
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
	{
		query:  `select customer_id from customer limit 100 offset 10`,
		expect: `(LogicalLimit 100 10 (LogicalProjection customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by customer_id`,
		expect: `(LogicalProjection customer.customer_id (LogicalSort customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by modified_date`,
		expect: `(LogicalProjection customer.customer_id (LogicalSort customer.modified_date (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by modified_date limit 100 offset 10`,
		expect: `(LogicalLimit 100 10 (LogicalProjection customer.customer_id (LogicalSort customer.modified_date (LogicalGet customer))))`,
	},
	{
		query:  `select customer_id from customer order by customer_id + 1`,
		expect: `(LogicalProjection customer.customer_id (LogicalSort $orderby.$orderbycol1 (LogicalProjection customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:$add customer.customer_id 0x1):$orderby.$orderbycol1 (LogicalGet customer))))`,
	},
	{
		query:  `select customer_id from (select customer_id from customer) as foo`,
		expect: `(LogicalProjection customer.customer_id (LogicalProjection customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `with foo as (select customer_id from customer) select customer_id from foo`,
		expect: `(LogicalProjection foo.customer_id (LogicalProjection customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select store_id from customer group by 1`,
		expect: `(LogicalProjection $groupby.store_id (LogicalAggregate customer.store_id:$groupby.store_id (LogicalGet customer)))`,
	},
	{
		query:  `select store_id from customer group by 1 having count(*) > 1`,
		expect: `(LogicalProjection $groupby.store_id (LogicalFilter (ZetaSQL:$greater $aggregate.$agg1 1) (LogicalAggregate customer.store_id:$groupby.store_id (ZetaSQL:$count_star):$aggregate.$agg1 (LogicalGet customer))))`,
	},
	{
		query:  `select distinct store_id from customer`,
		expect: `(LogicalAggregate customer.store_id:$distinct.store_id (LogicalGet customer))`,
	},
	{
		query:  `select first_name from person where person_id in (select person_id from customer)`,
		expect: `(LogicalProjection person.first_name (LogicalFilter (In person.person_id [] (LogicalProjection customer.person_id (LogicalGet customer))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where person_id not in (select person_id from customer)`,
		expect: `(LogicalProjection person.first_name (LogicalFilter (ZetaSQL:$not (In person.person_id [] (LogicalProjection customer.person_id (LogicalGet customer)))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `(LogicalProjection person.first_name (LogicalFilter (Exists [person.person_id] (LogicalProjection customer.person_id (LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id) (LogicalGet customer)))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where not exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `(LogicalProjection person.first_name (LogicalFilter (ZetaSQL:$not (Exists [person.person_id] (LogicalProjection customer.person_id (LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id) (LogicalGet customer))))) (LogicalGet person)))`,
	},
	{
		query:  `select array(select person_id from person) as ids`,
		expect: `(LogicalProjection (Array [] (LogicalProjection person.person_id (LogicalGet person))):$query.ids (LogicalGet))`,
	},
	{
		query:  `select array(select person_id from customer where customer.store_id = store.store_id) as ids from store`,
		expect: `(LogicalProjection (Array [store.store_id] (LogicalProjection customer.person_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalGet customer)))):$query.ids (LogicalGet store))`,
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
		var opt Converter
		expr := opt.convertAnyStmt(resp.GetResolvedStatement())
		actual := expr.String()
		if actual != tt.expect {
			t.Errorf("convertAnyStmt:\n\tinput\t\t%s\n\texpected\t%s\n\tactual\t\t%s", tt.query, tt.expect, actual)
		}
	}
}
