package opt

import (
	"context"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

var optTests = []struct {
	query, expect string
	rules         ruleMask
}{
	{
		query: `select "foo" as a`,
		expect: `Project "foo":$query.a
					TableFreeScan`,
	},
	{
		query: `select customer_id from customer`,
		expect: `Project customer.customer_id
					SeqScan customer`,
	},
	{
		query: `select customer_id from customer where store_id = 1`,
		expect: `Project customer.customer_id
					Filter (ZetaSQL:$equal customer.store_id 1)
						SeqScan customer`,
		rules: implementationRules,
	},
	{
		query: `select customer_id from customer where store_id = 1`,
		expect: `Project customer.customer_id
					SeqScan (ZetaSQL:$equal customer.store_id 1) customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						SeqScan customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `Project customer.customer_id store.store_id
					Filter (ZetaSQL:$equal customer.store_id store.store_id)
						NestedLoop InnerJoinType
							SeqScan customer
							SeqScan store`,
		rules: implementationRules,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `Project customer.customer_id store.store_id
					HashJoin InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `Project customer.customer_id store.store_id
					Filter (ZetaSQL:$equal customer.store_id store.store_id)
						NestedLoop OuterJoinType
							SeqScan customer
							SeqScan store`,
		rules: implementationRules,
	},
	{
		query: `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `Project customer.customer_id store.store_id
					HashJoin OuterJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan customer
						SeqScan store`,
	},
	{
		query: `select customer_id from customer limit 100 offset 10`,
		expect: `Limit 100 10
					Project customer.customer_id
						SeqScan customer`,
	},
	{
		query: `select customer_id from customer order by modified_date`,
		expect: `Project customer.customer_id
					Sort customer.modified_date
						SeqScan customer`,
	},
	{
		query: `select store_id from customer group by 1`,
		expect: `Project $groupby.store_id
					Aggregate customer.store_id:$groupby.store_id
						SeqScan customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `Project store.name:$query.$col1
					RecursiveSingleJoin [customer.store_id]
						Project store.name
							Filter (ZetaSQL:$equal store.store_id customer.store_id)
								SeqScan store
						SeqScan customer`,
		rules: implementationRules,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `Project store.name:$query.$col1
					SingleJoin (ZetaSQL:$equal store.store_id customer.store_id)
						Project store.name store.store_id
							SeqScan store
						SeqScan customer`,
	},
	{
		query: `select (select 1)`,
		expect: `Project $expr_subquery.$col1:$query.$col1
					SingleJoin
						Project 1:$expr_subquery.$col1
							TableFreeScan
						TableFreeScan`,
	},
	{
		query: `select first_name from person where person_id in (select person_id from customer)`,
		expect: `Project person.first_name
					Filter $mark.$in
						RecursiveMarkJoin $mark.$in [person.person_id]
							Filter (ZetaSQL:$equal person.person_id customer.person_id)
								Project customer.person_id
									SeqScan customer
							SeqScan person`,
		rules: implementationRules,
	},
	{
		query: `select first_name from person where person_id in (select person_id from customer)`,
		expect: `Project person.first_name
					HashJoin SemiJoinType (ZetaSQL:$equal person.person_id customer.person_id)
						Project customer.person_id
							SeqScan customer
						SeqScan person`,
	},
	{
		query: `select first_name from person where person_id in (select person_id from customer) or person_id = 1`,
		expect: `Project person.first_name
					Filter (ZetaSQL:$or $mark.$in (ZetaSQL:$equal person.person_id 1))
						MarkJoin $mark.$in (ZetaSQL:$equal person.person_id customer.person_id)
							Project customer.person_id
								SeqScan customer
							SeqScan person`,
	},
	{
		query: `select store_id, (select count(1) from customer where customer.store_id = store.store_id) as customers from store`,
		expect: `Project store.store_id $aggregate.$agg1:$query.customers
					RecursiveSingleJoin [store.store_id]
						Project $aggregate.$agg1
							Aggregate (ZetaSQL:count 1):$aggregate.$agg1
								Filter (ZetaSQL:$equal customer.store_id store.store_id)
									SeqScan customer
						SeqScan store`,
		rules: implementationRules,
	},
	{
		query: `select store_id, (select count(1) from customer where customer.store_id = store.store_id) as customers from store`,
		expect: `Project store.store_id $aggregate.$agg1:$query.customers
					SingleJoin (ZetaSQL:$equal customer.store_id store.store_id)
						Project $aggregate.$agg1 customer.store_id
							Aggregate customer.store_id (ZetaSQL:count 1):$aggregate.$agg1
								SeqScan customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.customer_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						SeqScan (ZetaSQL:$equal customer.customer_id 1) customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						SeqScan (ZetaSQL:$equal store.store_id 1) store
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id and customer.customer_id = 1`,
		expect: `Project customer.customer_id store.store_id
					HashJoin InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan (ZetaSQL:$equal customer.customer_id 1) customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id and store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					HashJoin InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan (ZetaSQL:$equal store.store_id 1) store
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer left join store on customer.store_id = store.store_id where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					HashJoin LeftJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan (ZetaSQL:$equal store.store_id 1) store
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer right join store on customer.store_id = store.store_id where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					HashJoin RightJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan customer
						SeqScan (ZetaSQL:$equal store.store_id 1) store`,
	},
}

var convertTests = []struct{ query, expect string }{
	{
		query: `select "foo" as a`,
		expect: `LogicalProject "foo":$query.a
					LogicalGet`,
	},
	{
		query: `select customer_id as a from customer`,
		expect: `LogicalProject customer.customer_id
					LogicalGet customer`,
	},
	{
		query: `select customer_id as a, "foo" as b from customer`,
		expect: `LogicalProject customer.customer_id "foo":$query.b
					LogicalGet customer`,
	},
	{
		query: `select customer_id from customer where store_id = 1`,
		expect: `LogicalProject customer.customer_id
					LogicalFilter (ZetaSQL:$equal customer.store_id 1)
						LogicalGet customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store`,
		expect: `LogicalProject customer.customer_id store.store_id
					LogicalJoin InnerJoinType
						LogicalGet customer
						LogicalGet store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id`,
		expect: `LogicalProject customer.customer_id store.store_id
					LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
						LogicalJoin InnerJoinType
							LogicalGet customer
							LogicalGet store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer join store on customer.store_id = store.store_id`,
		expect: `LogicalProject customer.customer_id store.store_id
					LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
						LogicalJoin InnerJoinType
							LogicalGet customer
							LogicalGet store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer left join store on customer.store_id = store.store_id`,
		expect: `LogicalProject customer.customer_id store.store_id
					LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
						LogicalJoin LeftJoinType
							LogicalGet store
							LogicalGet customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer full outer join store on customer.store_id = store.store_id`,
		expect: `LogicalProject customer.customer_id store.store_id
					LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
						LogicalJoin OuterJoinType
							LogicalGet customer
							LogicalGet store`,
	},
	{
		query: `select customer_id from customer limit 100 offset 10`,
		expect: `LogicalLimit 100 10
					LogicalProject customer.customer_id
						LogicalGet customer`,
	},
	{
		query: `select customer_id from customer order by customer_id`,
		expect: `LogicalProject customer.customer_id
					LogicalSort customer.customer_id
						LogicalGet customer`,
	},
	{
		query: `select customer_id from customer order by modified_date`,
		expect: `LogicalProject customer.customer_id
					LogicalSort customer.modified_date
						LogicalGet customer`,
	},
	{
		query: `select customer_id from customer order by modified_date limit 100 offset 10`,
		expect: `LogicalLimit 100 10
					LogicalProject customer.customer_id
						LogicalSort customer.modified_date
							LogicalGet customer`,
	},
	{
		query: `select customer_id from customer order by customer_id + 1`,
		expect: `LogicalProject customer.customer_id
					LogicalSort $orderby.$orderbycol1
						LogicalProject customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:$add customer.customer_id 0x1):$orderby.$orderbycol1
							LogicalGet customer`,
	},
	{
		query: `select customer_id from (select customer_id from customer) as foo`,
		expect: `LogicalProject customer.customer_id
					LogicalProject customer.customer_id
						LogicalGet customer`,
	},
	{
		query: `with foo as (select customer_id from customer) select customer_id from foo`,
		expect: `LogicalProject foo.customer_id
					LogicalProject customer.customer_id
						LogicalGet customer`,
	},
	{
		query: `select store_id from customer group by 1`,
		expect: `LogicalProject $groupby.store_id
					LogicalAggregate customer.store_id:$groupby.store_id
						LogicalGet customer`,
	},
	{
		query: `select store_id from customer group by 1 having count(*) > 1`,
		expect: `LogicalProject $groupby.store_id
					LogicalFilter (ZetaSQL:$greater $aggregate.$agg1 1)
						LogicalAggregate customer.store_id:$groupby.store_id (ZetaSQL:$count_star):$aggregate.$agg1
							LogicalGet customer`,
	},
	{
		query: `select distinct store_id from customer`,
		expect: `LogicalAggregate customer.store_id:$distinct.store_id
					LogicalGet customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `LogicalProject store.name:$query.$col1
					LogicalSingleJoin [customer.store_id]
						LogicalProject store.name
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select exists (select store_id from store where store.store_id = customer.store_id) as ok from customer`,
		expect: `LogicalProject $mark.$exists:$query.ok
					LogicalMarkJoin [customer.store_id]
						LogicalProject store.store_id
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select 1 in (select store_id from store where store.store_id = customer.store_id) as ok from customer`,
		expect: `LogicalProject $mark.$in:$query.ok
					LogicalMarkJoin [customer.store_id]
						LogicalFilter (ZetaSQL:$equal 0x1 store.store_id)
							LogicalProject store.store_id
								LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
									LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select 1 from person where exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$exists
						LogicalMarkJoin [person.person_id]
							LogicalProject customer.person_id
								LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
									LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where not exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter (ZetaSQL:$not $mark.$exists)
						LogicalMarkJoin [person.person_id]
							LogicalProject customer.person_id
								LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
									LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where person_id in (select person_id from customer)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$in
						LogicalMarkJoin [person.person_id]
							LogicalFilter (ZetaSQL:$equal person.person_id customer.person_id)
								LogicalProject customer.person_id
									LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where person_id not in (select person_id from customer)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter (ZetaSQL:$not $mark.$in)
						LogicalMarkJoin [person.person_id]
							LogicalFilter (ZetaSQL:$equal person.person_id customer.person_id)
								LogicalProject customer.person_id
									LogicalGet customer
							LogicalGet person`,
	},
}

var sql zetasql.ZetaSqlLocalServiceClient

func TestOptimizer(t *testing.T) {
	var cleanup func()
	sql, cleanup = zclient.MockZetaSql()
	defer cleanup()
	t.Run("convert", testConvert)
	t.Run("optimize", testOptimize)
}

func testConvert(t *testing.T) {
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
		var s strings.Builder
		expr.explain(nil, 2, &s)
		actual := s.String()
		tt.expect = strings.ReplaceAll(tt.expect, "\n", "\n")
		actual = strings.ReplaceAll(actual, "\n", "\n\t\t")
		tt.expect = strings.ReplaceAll(tt.expect, "\r", "")
		actual = strings.ReplaceAll(actual, "\r", "")
		tt.expect = strings.TrimSpace(tt.expect)
		actual = strings.TrimSpace(actual)
		if tt.expect != actual {
			t.Errorf("optimize:\n\tinput:\t\t%s\n\texpected:\t%s\n\tactual:\t\t%s", tt.query, tt.expect, actual)
		}
	}
}

func testOptimize(t *testing.T) {
	for _, tt := range optTests {
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.SimpleCatalog = zclient.AdventureWorks()
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		var opt Optimizer
		if tt.rules != 0 {
			opt.rules = tt.rules
		} else {
			opt.rules = allRules
		}
		expr := opt.Convert(resp.GetResolvedStatement())
		optimized, _ := opt.Optimize(expr)
		var s strings.Builder
		optimized.explain(&opt.ss, 2, &s)
		actual := s.String()
		tt.expect = strings.ReplaceAll(tt.expect, "\n", "\n")
		actual = strings.ReplaceAll(actual, "\n", "\n\t\t")
		tt.expect = strings.ReplaceAll(tt.expect, "\r", "")
		actual = strings.ReplaceAll(actual, "\r", "")
		tt.expect = strings.TrimSpace(tt.expect)
		actual = strings.TrimSpace(actual)
		if tt.expect != actual {
			t.Errorf("optimize:\n\tinput:\t\t%s\n\texpected:\t%s\n\tactual:\t\t%s", tt.query, tt.expect, actual)
		}
	}
}
