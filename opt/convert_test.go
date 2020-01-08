package opt

import (
	"context"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

var convertTests = []struct {
	query, expect string
	only          bool
}{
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
						LogicalJoin RightJoinType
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
		expect: `LogicalWith foo
					LogicalProject customer.customer_id
						LogicalGet customer
					LogicalProject foo.customer_id
						LogicalGetWith foo`,
	},
	{
		query: `select store_id from customer group by 1`,
		expect: `LogicalProject $groupby.store_id
					LogicalAggregate $groupby.store_id
						LogicalProject customer.store_id:$groupby.store_id
							LogicalGet customer`,
	},
	{
		query: `select store_id from customer group by 1 having count(*) > 1`,
		expect: `LogicalProject $groupby.store_id
					LogicalFilter (ZetaSQL:$greater $aggregate.$agg1 1)
						LogicalAggregate $groupby.store_id (ZetaSQL:$count_star):$aggregate.$agg1
							LogicalProject customer.store_id:$groupby.store_id
								LogicalGet customer`,
	},
	{
		query: `select count(*) from person`,
		expect: `LogicalProject $aggregate.$agg1
					LogicalAggregate (ZetaSQL:$count_star):$aggregate.$agg1
						LogicalProject
							LogicalGet person`,
	},
	{
		query: `select sum(1) from person`,
		expect: `LogicalProject $aggregate.$agg1
					LogicalAggregate (ZetaSQL:sum $project.$agg1):$aggregate.$agg1
						LogicalProject 1:$project.$agg1
							LogicalGet person`,
	},
	{
		query: `select distinct store_id from customer`,
		expect: `LogicalAggregate $distinct.store_id
					LogicalProject customer.store_id:$distinct.store_id
						LogicalGet customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `LogicalProject store.name:$query.$col1
					LogicalJoin SingleJoinType
						LogicalProject store.name
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select exists (select store_id from store where store.store_id = customer.store_id) as ok from customer`,
		expect: `LogicalProject $mark.$exists:$query.ok
					LogicalJoin MarkJoinType
						LogicalProject store.store_id
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select 1 in (select store_id from store where store.store_id = customer.store_id) as ok from customer`,
		expect: `LogicalProject $mark.$in:$query.ok
					LogicalJoin MarkJoinType (ZetaSQL:$equal 0x1 store.store_id)
						LogicalProject store.store_id
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
	},
	{
		query: `select 1 from person where exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$exists
						LogicalJoin MarkJoinType
							LogicalProject customer.person_id
								LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
									LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where not exists (select person_id from customer where customer.person_id = person.person_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter (ZetaSQL:$not $mark.$exists)
						LogicalJoin MarkJoinType
							LogicalProject customer.person_id
								LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
									LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where person_id in (select person_id from customer)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$in
						LogicalJoin MarkJoinType (ZetaSQL:$equal person.person_id customer.person_id)
							LogicalProject customer.person_id
								LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 from person where person_id not in (select person_id from customer)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter (ZetaSQL:$not $mark.$in)
						LogicalJoin MarkJoinType (ZetaSQL:$equal person.person_id customer.person_id)
							LogicalProject customer.person_id
								LogicalGet customer
							LogicalGet person`,
	},
	{
		query: `select 1 as a, 2 as b union all select 4 as b, 3 as a union all select 5 as a, 6 as b`,
		expect: `LogicalSetOperation Union All
					LogicalProject 5:$union_all3.a 6:$union_all3.b
						LogicalGet
					LogicalSetOperation Union All
						LogicalProject 4:$union_all2.b 3:$union_all2.a
							LogicalGet
						LogicalProject 1:$union_all1.a 2:$union_all1.b
							LogicalGet`,
	},
	{
		query: `select cast(customer_id as string) from customer`,
		expect: `LogicalProject (Cast customer.customer_id string):$query.$col1
					LogicalGet customer`,
	},
	{
		query: `select cast(0 as numeric) as bignum`,
		expect: `LogicalProject 0:$query.bignum
					LogicalGet`,
	},
	{
		query: `select 1 from person, store where person.person_id in (select person_id from customer where customer.store_id = store.store_id)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$in
						LogicalJoin MarkJoinType (ZetaSQL:$equal person.person_id customer.person_id)
							LogicalProject customer.person_id
								LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
									LogicalGet customer
							LogicalJoin InnerJoinType
								LogicalGet person
								LogicalGet store`,
	},
	{
		query: `select 1 from person, customer, store where person.person_id = customer.person_id and customer.store_id in (select store_id from store)`,
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter (ZetaSQL:$equal person.person_id customer.person_id) $mark.$in
						LogicalJoin MarkJoinType (ZetaSQL:$equal customer.store_id store.store_id)
							LogicalProject store.store_id
								LogicalGet store
							LogicalJoin InnerJoinType
								LogicalJoin InnerJoinType
									LogicalGet person
									LogicalGet customer
								LogicalGet store`,
	},
	{
		query: `insert into person (person_id, first_name, last_name, modified_date) values (1, "Foo", "Bar", current_timestamp())`,
		expect: `LogicalInsert person person.person_id person.first_name person.last_name person.modified_date
					LogicalValues (0x1 "Foo" "Bar" (ZetaSQL:current_timestamp))
						LogicalGet`,
	},
	{
		query: `insert into person (person_id, first_name, last_name, modified_date) values (1, "Foo", "Bar", (select current_timestamp()))`,
		expect: `LogicalInsert person person.person_id person.first_name person.last_name person.modified_date
					LogicalValues (0x1 "Foo" "Bar" $expr_subquery.$col1)
						LogicalJoin SingleJoinType
							LogicalProject (ZetaSQL:current_timestamp):$expr_subquery.$col1
								LogicalGet
							LogicalGet`,
	},
	{
		query: `insert into person (person_id, modified_date) values (1, (select current_timestamp())), (2, (select current_timestamp()))`,
		expect: `LogicalInsert person person.person_id person.modified_date
					LogicalValues (0x1 $expr_subquery.$col1) (0x2 $expr_subquery.$col1)
						LogicalJoin SingleJoinType
							LogicalProject (ZetaSQL:current_timestamp):$expr_subquery.$col1
								LogicalGet
							LogicalJoin SingleJoinType
								LogicalProject (ZetaSQL:current_timestamp):$expr_subquery.$col1
									LogicalGet
								LogicalGet`,
	},
	{
		query: `update person set first_name = 'Foo' where person_id = 1`,
		expect: `LogicalUpdate person.first_name=$update.$col1
					LogicalProject "Foo":$update.$col1
						LogicalFilter (ZetaSQL:$equal person.person_id 1)
							LogicalGet person`,
	},
	{
		query: `update person set first_name = (select last_name) where person_id = 1`,
		expect: `LogicalUpdate person.first_name=$update.$col1
					LogicalProject $expr_subquery.last_name:$update.$col1
						LogicalJoin SingleJoinType
							LogicalProject person.last_name:$expr_subquery.last_name
								LogicalGet
							LogicalFilter (ZetaSQL:$equal person.person_id 1)
								LogicalGet person`,
	},
	{
		query: `update customer set account_number = account_number + 1 from person where customer.person_id = person.person_id`,
		expect: `LogicalUpdate customer.account_number=$update.$col1
					LogicalProject (ZetaSQL:$add customer.account_number 0x1):$update.$col1
						LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
							LogicalJoin InnerJoinType
								LogicalGet customer
								LogicalGet person`,
	},
	{
		query: `update customer set account_number = (select person.person_id) from person where customer.person_id = person.person_id`,
		expect: `LogicalUpdate customer.account_number=$update.$col1
					LogicalProject $expr_subquery.person_id:$update.$col1
						LogicalJoin SingleJoinType
							LogicalProject person.person_id:$expr_subquery.person_id
								LogicalGet
							LogicalFilter (ZetaSQL:$equal customer.person_id person.person_id)
								LogicalJoin InnerJoinType
									LogicalGet customer
									LogicalGet person`,
	},
	{
		query: `update customer set account_number = 0 where person_id in (select person_id from person where first_name = 'Joe')`,
		expect: `LogicalUpdate customer.account_number=$update.$col1
					LogicalProject 0x0:$update.$col1
						LogicalFilter $mark.$in
							LogicalJoin MarkJoinType (ZetaSQL:$equal customer.person_id person.person_id)
								LogicalProject person.person_id
									LogicalFilter (ZetaSQL:$equal person.first_name "Joe")
										LogicalGet person
								LogicalGet customer`,
	},
	{
		query: `delete customer where person_id = 1`,
		expect: `LogicalDelete customer
					LogicalFilter (ZetaSQL:$equal customer.person_id 1)
						LogicalGet customer`,
	},
	{
		query:  `create database foo`,
		expect: `LogicalDML CreateDatabase foo`,
	},
	{
		query:  `create table foo (id int64 primary key, attr string)`,
		expect: `LogicalDML CreateTable foo (id int64) (attr string) (PrimaryKey 0)`,
	},
	{
		query:  `create or replace table foo (id int64 primary key, attr string)`,
		expect: `LogicalDML CreateTable foo (id int64) (attr string) (PrimaryKey 0) OrReplace`,
	},
	{
		query:  `create table foo (not_null int64 not null)`,
		expect: `LogicalDML CreateTable foo (not_null int64 NotNull)`,
	},
	{
		query:  `create table foo (not_null int64 as (0))`,
		expect: `LogicalDML CreateTable foo (not_null int64 (Default 0))`,
	},
	{
		query:  `create table foo (foo_customer int64 references customer (person_id))`,
		expect: `LogicalDML CreateTable foo (foo_customer int64) (ForeignKey [0] customer [1]))`,
	},
	{
		query:  `create table foo (id int64, data string) partition by (id) cluster by (id)`,
		expect: `LogicalDML CreateTable foo (id int64) (data string) (PartitionBy 0) (ClusterBy 0)`,
	},
	{
		query: `create table foo (person_id uint64 primary key, store_id uint64) as select person_id, store_id from customer`,
		expect: `LogicalDML CreateTable foo (person_id uint64) (store_id uint64) (PrimaryKey 0)
					LogicalProject customer.person_id:foo.person_id customer.store_id:foo.store_id
						LogicalProject customer.person_id customer.store_id
							LogicalGet customer`,
	},
	{
		query:  `create index first_name_index on person (first_name)`,
		expect: `LogicalDML CreateIndex first_name_index (first_name)`,
	},
	{
		query:  `create index first_name_index on person (first_name desc)`,
		expect: `LogicalDML CreateIndex first_name_index (first_name Desc)`,
	},
	{
		query:  `create unique index first_name_index on person (first_name)`,
		expect: `LogicalDML CreateIndex first_name_index (first_name) Unique`,
	},
	{
		query:  `alter table customer add column foo string`,
		expect: `LogicalDML AlterTable customer (AddColumn foo string)`,
	},
	{
		query:  `alter table if exists customer add column foo string`,
		expect: `LogicalDML AlterTable customer IfExists (AddColumn foo string)`,
	},
	{
		query:  `rename column person.last_name to name`,
		expect: `LogicalDML Rename ObjectTypeColumn person.last_name name`,
	},
	{
		query:  `RENAME COLUMN PERSON.LAST_NAME TO NAME`,
		expect: `LogicalDML Rename ObjectTypeColumn PERSON.LAST_NAME NAME`,
	},
	{
		query:  `alter table person drop column last_name`,
		expect: `LogicalDML AlterTable person (DropColumn last_name)`,
	},
	{
		query:  `drop table person`,
		expect: `LogicalDML Drop person`,
	},
}

func TestConvert(t *testing.T) {
	sql := zclient.MockZetaSql()
	schema, _ := AdventureWorks()
	only := false
	for _, tt := range convertTests {
		only = only || tt.only
	}
	for _, tt := range convertTests {
		if tt.only != only {
			continue
		}
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			panic(err)
		}
		expr := Convert(resp.GetResolvedStatement())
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
	if only {
		t.Error("not all tests were run")
	}
}
