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
		expect: `(LogicalProject "foo":$query.a (LogicalGet))`,
	},
	{
		query:  `select customer_id as a from customer`,
		expect: `(LogicalProject customer.customer_id (LogicalGet customer))`,
	},
	{
		query:  `select customer_id as a, "foo" as b from customer`,
		expect: `(LogicalProject customer.customer_id "foo":$query.b (LogicalGet customer))`,
	},
	{
		query:  `select customer_id from customer where store_id = 1`,
		expect: `(LogicalProject customer.customer_id (LogicalFilter (ZetaSQL:$equal customer.store_id 1) (LogicalGet customer)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store`,
		expect: `(LogicalProject customer.customer_id store.store_id (LogicalJoin InnerJoinType (LogicalGet customer) (LogicalGet store)))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `(LogicalProject customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalJoin InnerJoinType (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer join store on customer.store_id = store.store_id`,
		expect: `(LogicalProject customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalJoin InnerJoinType (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer left join store on customer.store_id = store.store_id`,
		expect: `(LogicalProject customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalJoin LeftJoinType (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `(LogicalProject customer.customer_id store.store_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalJoin OuterJoinType (LogicalGet customer) (LogicalGet store))))`,
	},
	{
		query:  `select customer_id from customer limit 100 offset 10`,
		expect: `(LogicalLimit 100 10 (LogicalProject customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by customer_id`,
		expect: `(LogicalProject customer.customer_id (LogicalSort customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by modified_date`,
		expect: `(LogicalProject customer.customer_id (LogicalSort customer.modified_date (LogicalGet customer)))`,
	},
	{
		query:  `select customer_id from customer order by modified_date limit 100 offset 10`,
		expect: `(LogicalLimit 100 10 (LogicalProject customer.customer_id (LogicalSort customer.modified_date (LogicalGet customer))))`,
	},
	{
		query:  `select customer_id from customer order by customer_id + 1`,
		expect: `(LogicalProject customer.customer_id (LogicalSort $orderby.$orderbycol1 (LogicalProject customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:$add customer.customer_id 0x1):$orderby.$orderbycol1 (LogicalGet customer))))`,
	},
	{
		query:  `select customer_id from (select customer_id from customer) as foo`,
		expect: `(LogicalProject customer.customer_id (LogicalProject customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `with foo as (select customer_id from customer) select customer_id from foo`,
		expect: `(LogicalProject foo.customer_id (LogicalProject customer.customer_id (LogicalGet customer)))`,
	},
	{
		query:  `select store_id from customer group by 1`,
		expect: `(LogicalProject $groupby.store_id (LogicalAggregate customer.store_id:$groupby.store_id (LogicalGet customer)))`,
	},
	{
		query:  `select store_id from customer group by 1 having count(*) > 1`,
		expect: `(LogicalProject $groupby.store_id (LogicalFilter (ZetaSQL:$greater $aggregate.$agg1 1) (LogicalAggregate customer.store_id:$groupby.store_id (ZetaSQL:$count_star):$aggregate.$agg1 (LogicalGet customer))))`,
	},
	{
		query:  `select distinct store_id from customer`,
		expect: `(LogicalAggregate customer.store_id:$distinct.store_id (LogicalGet customer))`,
	},
	{
		query:  `select first_name from person where person_id in (select person_id from customer)`,
		expect: `(LogicalProject person.first_name (LogicalFilter (In person.person_id [] (LogicalProject customer.person_id (LogicalGet customer))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where person_id not in (select person_id from customer)`,
		expect: `(LogicalProject person.first_name (LogicalFilter (ZetaSQL:$not (In person.person_id [] (LogicalProject customer.person_id (LogicalGet customer)))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `(LogicalProject person.first_name (LogicalFilter (Exists [person.person_id] (LogicalProject customer.person_id (LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id) (LogicalGet customer)))) (LogicalGet person)))`,
	},
	{
		query:  `select first_name from person where not exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `(LogicalProject person.first_name (LogicalFilter (ZetaSQL:$not (Exists [person.person_id] (LogicalProject customer.person_id (LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id) (LogicalGet customer))))) (LogicalGet person)))`,
	},
	{
		query:  `select array(select person_id from person) as ids`,
		expect: `(LogicalProject (Array [] (LogicalProject person.person_id (LogicalGet person))):$query.ids (LogicalGet))`,
	},
	{
		query:  `select array(select person_id from customer where customer.store_id = store.store_id) as ids from store`,
		expect: `(LogicalProject (Array [store.store_id] (LogicalProject customer.person_id (LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id) (LogicalGet customer)))):$query.ids (LogicalGet store))`,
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
		var conv Converter
		expr := conv.convertAnyStmt(resp.GetResolvedStatement())
		actual := expr.String()
		if actual != tt.expect {
			t.Errorf("convertAnyStmt:\n\tinput\t\t%s\n\texpected\t%s\n\tactual\t\t%s", tt.query, tt.expect, actual)
		}
	}
}
