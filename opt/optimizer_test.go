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
	only, verbose bool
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
					IndexScan (ZetaSQL:$equal customer.store_id 1) customer (store_id)`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						SeqScan store
						SeqScan customer`,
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
						SeqScan store
						SeqScan customer`,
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
					Aggregate $groupby.store_id
						Project customer.store_id:$groupby.store_id
							SeqScan customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `LogicalProject store.name:$query.$col1
					LogicalJoin SingleJoinType
						LogicalProject store.name
							LogicalFilter (ZetaSQL:$equal store.store_id customer.store_id)
								LogicalGet store
						LogicalGet customer`,
		rules: implementationRules,
	},
	{
		query: `select (select name from store where store.store_id = customer.store_id) from customer`,
		expect: `Project store.name:$query.$col1
					HashJoin SingleJoinType (ZetaSQL:$equal store.store_id customer.store_id)
						Project store.name store.store_id
							SeqScan store
						SeqScan customer`,
	},
	{
		query: `select (select 1)`,
		expect: `Project 1:$query.$col1
					TableFreeScan`,
	},
	{
		query: `select first_name from person where person_id in (select person_id from customer)`,
		expect: `Project person.first_name
					Filter $mark.$in
						HashJoin MarkJoinType (ZetaSQL:$equal person.person_id customer.person_id)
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
					HashJoin MarkJoinType (ZetaSQL:$or $mark.$in (ZetaSQL:$equal person.person_id 1)) (ZetaSQL:$equal person.person_id customer.person_id)
						Project customer.person_id
							SeqScan customer
						SeqScan person`,
	},
	{
		query: `select store_id, (select count(1) from customer where customer.store_id = store.store_id) as customers from store`,
		expect: `LogicalProject store.store_id $aggregate.$agg1:$query.customers
					LogicalJoin SingleJoinType
						LogicalProject $aggregate.$agg1
							LogicalAggregate (ZetaSQL:count $project.$agg1):$aggregate.$agg1
								LogicalProject 1:$project.$agg1
									LogicalFilter (ZetaSQL:$equal customer.store_id store.store_id)
										LogicalGet customer
						LogicalGet store`,
		rules: implementationRules,
	},
	{
		query: `select store_id, (select count(1) from customer where customer.store_id = store.store_id) as customers from store`,
		expect: `Project store.store_id $aggregate.$agg1:$query.customers
					HashJoin SingleJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						Project $aggregate.$agg1 customer.store_id
							Aggregate customer.store_id (ZetaSQL:count $project.$agg1):$aggregate.$agg1
								Project customer.store_id 1:$project.$agg1
									SeqScan customer
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.customer_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						IndexScan (ZetaSQL:$equal customer.customer_id 1) customer (customer_id)
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType
						IndexScan (ZetaSQL:$equal store.store_id 1) store (store_id)
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id and customer.customer_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						IndexScan (ZetaSQL:$equal customer.customer_id 1) customer (customer_id)
						SeqScan store`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer, store where customer.store_id = store.store_id and store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						IndexScan (ZetaSQL:$equal store.store_id 1) store (store_id)
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer left join store on customer.store_id = store.store_id where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop RightJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						IndexScan (ZetaSQL:$equal store.store_id 1) store (store_id)
						SeqScan customer`,
	},
	{
		query: `select customer.customer_id, store.store_id from customer right join store on customer.store_id = store.store_id where store.store_id = 1`,
		expect: `Project customer.customer_id store.store_id
					NestedLoop RightJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						SeqScan customer
						IndexScan (ZetaSQL:$equal store.store_id 1) store (store_id)`,
	},
	{
		query: `select 1 as a union all select 2 as a`,
		expect: `SetOperation Union All
					Project 2:$union_all2.a
						TableFreeScan
					Project 1:$union_all1.a
						TableFreeScan`,
	},
	{
		query: `select 1 from (select *, rand() as random from customer) where customer_id < random and customer_id <> 0`,
		expect: `Project 1:$query.$col1
					Filter (ZetaSQL:$less (Cast customer.customer_id float64) $subquery1.random)
						Project customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:rand):$subquery1.random
							SeqScan (ZetaSQL:$not_equal customer.customer_id 0) customer`,
	},
	{
		query: `select * from (select * from (select customer_id / 2 as id from customer) where id > 10) where id < 100`,
		expect: `Project $subquery2.id
					Filter (ZetaSQL:$greater $subquery2.id 10) (ZetaSQL:$less $subquery2.id 100)
						Project (ZetaSQL:$divide (Cast customer.customer_id float64) 2):$subquery2.id
							SeqScan customer`,
	},
	{
		query: `select 1 from person, store where person.person_id in (select person_id from customer where customer.store_id = store.store_id)`,
		// TODO this is equivalent to:
		//    select 1 from person, customer, store where person.person_id = customer.person_id and customer.store_id = store.store_id
		// but you need to know that (person_id, store_id) is unique in customer to realize that you can convert the semi-join to an inner-join.
		expect: `Project 1:$query.$col1
					HashJoin SemiJoinType (ZetaSQL:$equal customer.store_id store.store_id) (ZetaSQL:$equal person.person_id customer.person_id)
						Project customer.person_id customer.store_id
							SeqScan customer
						NestedLoop InnerJoinType
							SeqScan store
							SeqScan person`,
	},
	{
		query: `select 1 from person, customer where person.person_id = customer.person_id and customer.store_id in (select store_id from store)`,
		expect: `Project 1:$query.$col1
					HashJoin SemiJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						Project store.store_id
							SeqScan store
						HashJoin InnerJoinType (ZetaSQL:$equal person.person_id customer.person_id)
							SeqScan person
							SeqScan customer`,
	},
	{
		query: `select 1 from customer
				 where exists (select 1 from person where person.person_id = customer.person_id)
				 and not exists (select 1 from store where store.store_id = customer.store_id and customer.modified_date > store.modified_date)`,
		expect: `Project 1:$query.$col1
					HashJoin AntiJoinType (ZetaSQL:$equal store.store_id customer.store_id) (ZetaSQL:$greater customer.modified_date store.modified_date)
						Project store.store_id store.modified_date 1:$expr_subquery.$col1
							SeqScan store
						Project true:$mark.$exists
							HashJoin SemiJoinType (ZetaSQL:$equal person.person_id customer.person_id)
								Project person.person_id 1:$expr_subquery.$col1
									SeqScan person
								SeqScan customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.customer_id), (select first_name from person where person.person_id = customer.person_id) from customer`,
		expect: `Project store.name:$query.$col1 person.first_name:$query.$col2
					HashJoin SingleJoinType (ZetaSQL:$equal person.person_id customer.person_id)
						Project person.first_name person.person_id
							SeqScan person
						HashJoin SingleJoinType (ZetaSQL:$equal store.store_id customer.customer_id)
							Project store.name store.store_id
								SeqScan store
							SeqScan customer`,
	},
	{
		query: `select (select name from store where store.store_id = customer.customer_id and store.name like 'A%'), (select first_name from person where person.person_id = customer.person_id) from customer`,
		expect: `Project store.name:$query.$col1 person.first_name:$query.$col2
					HashJoin SingleJoinType (ZetaSQL:$equal person.person_id customer.person_id)
						Project person.first_name person.person_id
							SeqScan person
						HashJoin SingleJoinType (ZetaSQL:$equal store.store_id customer.customer_id)
							Project store.name store.store_id
								SeqScan (ZetaSQL:$like store.name "A%") store
							SeqScan customer`,
	},
	{
		query: `select person_id from person where modified_date = (select max(modified_date) from person)`,
		expect: `Project person.person_id
					NestedLoop SingleJoinType (ZetaSQL:$equal person.modified_date $aggregate.$agg1)
						Project $aggregate.$agg1
							Aggregate (ZetaSQL:max person.modified_date):$aggregate.$agg1
								Project person.modified_date
									SeqScan person
						SeqScan person`,
	},
	{
		query: `select 1 from customer c1 where c1.customer_id in (select max(c2.customer_id) from customer c2 where c1.store_id = c2.store_id group by c2.account_number)`,
		expect: `Project 1:$query.$col1
					HashJoin SemiJoinType (ZetaSQL:$equal customer.store_id customer.store_id) (ZetaSQL:$equal customer.customer_id $aggregate.$agg1)
						Project $aggregate.$agg1 customer.store_id
							Aggregate $groupby.account_number customer.store_id (ZetaSQL:max customer.customer_id):$aggregate.$agg1
								Project customer.customer_id customer.store_id customer.account_number:$groupby.account_number
									SeqScan customer
						SeqScan customer`,
	},
	{
		query: `select 1 from customer c1 where c1.customer_id in (select max(c2.customer_id) from customer c2 where c1.store_id = c2.store_id group by c2.account_number, c1.account_number)`,
		// TODO this could be decorrelated by recognizing that c1.store_id is a constant in the subquery,
		// because it's a parameter of the subquery, and removing it from the group-by
		expect: `LogicalProject 1:$query.$col1
					LogicalFilter $mark.$in
						LogicalJoin MarkJoinType (ZetaSQL:$equal customer.customer_id $aggregate.$agg1)
							LogicalProject $aggregate.$agg1
								LogicalAggregate $groupby.account_number $groupby.account_number (ZetaSQL:max customer.customer_id):$aggregate.$agg1
									LogicalProject customer.customer_id customer.account_number:$groupby.account_number customer.account_number:$groupby.account_number
										LogicalFilter (ZetaSQL:$equal customer.store_id customer.store_id)
											LogicalGet customer
							LogicalGet customer`,
	},
	{
		query: `select 1 from person where person_id in (select person_id from customer where person.modified_date = customer.modified_date)`,
		expect: `Project 1:$query.$col1
					HashJoin SemiJoinType (ZetaSQL:$equal person.modified_date customer.modified_date) (ZetaSQL:$equal person.person_id customer.person_id)
						Project customer.person_id customer.modified_date
							SeqScan customer
						SeqScan person`,
	},
	{
		query: `select (select max(modified_date) from customer where customer.store_id = store.store_id and store.name like 'A%') from store`,
		expect: `Project $aggregate.$agg1:$query.$col1
					HashJoin SingleJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						Project $aggregate.$agg1 customer.store_id
							Aggregate customer.store_id (ZetaSQL:max customer.modified_date):$aggregate.$agg1
								Project customer.modified_date customer.store_id
									SeqScan customer
						SeqScan (ZetaSQL:$like store.name "A%") store`,
	},
	{
		query: `select (select max(modified_date) from customer where customer.store_id = store.store_id and customer.account_number > 100) from store`,
		expect: `Project $aggregate.$agg1:$query.$col1
					HashJoin SingleJoinType (ZetaSQL:$equal customer.store_id store.store_id)
						Project $aggregate.$agg1 customer.store_id
							Aggregate customer.store_id (ZetaSQL:max customer.modified_date):$aggregate.$agg1
								Project customer.modified_date customer.store_id
									SeqScan (ZetaSQL:$greater customer.account_number 100) customer
						SeqScan store`,
	},
	{
		query: `select customer_id 
				from customer c1, store where c1.store_id = store.store_id 
				and c1.modified_date in (select modified_date from customer c2 where c2.account_number > c1.account_number)`,
		expect: `Project customer.customer_id
					HashJoin SemiJoinType (ZetaSQL:$greater customer.account_number customer.account_number) (ZetaSQL:$equal customer.modified_date customer.modified_date)
						Project customer.modified_date customer.account_number
							SeqScan customer
						HashJoin InnerJoinType (ZetaSQL:$equal customer.store_id store.store_id)
							SeqScan store
							SeqScan customer`,
	},
	{
		query: `select customer_id from (select *, account_number - 1 as prev_account_number from customer) c1 where person_id in (select person_id from customer c2 where c1.prev_account_number = c2.account_number)`,
		expect: `Project customer.customer_id
					HashJoin SemiJoinType (ZetaSQL:$equal c1.prev_account_number customer.account_number) (ZetaSQL:$equal customer.person_id customer.person_id)
						Project customer.person_id customer.account_number
							SeqScan customer
						Project customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:$subtract customer.account_number 0x1):c1.prev_account_number
							SeqScan customer`,
	},
	{
		query: `select first_name from person where person_id in (select person_id from customer) order by modified_date limit 10`,
		// TODO eliminate project $mark.$in
		expect: `Limit 10 0
					Project person.first_name
						Sort person.modified_date
							Project true:$mark.$in
								HashJoin SemiJoinType (ZetaSQL:$equal person.person_id customer.person_id)
									Project customer.person_id
										SeqScan customer
									SeqScan person`,
	},
	{
		query: `select count(distinct account_number), sum(distinct account_number) from customer`,
		// TODO need to unpack distincts into multiple steps
		expect: `Project $aggregate.$agg1 $aggregate.$agg2
					Aggregate (ZetaSQL:count distinct customer.account_number):$aggregate.$agg1 (ZetaSQL:sum distinct customer.account_number):$aggregate.$agg2
						Project customer.account_number
							SeqScan customer`,
	},
	{
		query: `with foo as (select customer_id, store_id from customer) select f1.customer_id, f2.customer_id from foo f1, foo f2 where f1.store_id = f2.store_id`,
		expect: `CreateTempTable 
					Project customer.customer_id customer.store_id
						SeqScan customer
					Project foo.customer_id foo.customer_id
						HashJoin InnerJoinType (ZetaSQL:$equal foo.store_id foo.store_id)
							GetTempTable foo
							GetTempTable foo`,
	},
	{
		query: `with foo as (select * from customer) select customer_id from foo`,
		// TODO convert referentially transparent / singleton with clause to subquery
		expect: `CreateTempTable 
					Project customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date
						SeqScan customer
					Project foo.customer_id
						GetTempTable foo`,
	},
	{
		query: `with foo as (select customer_id, current_date() as r from customer) select customer_id, r from foo`,
		// TODO convert singleton with to subquery
		expect: `CreateTempTable 
					Project customer.customer_id (ZetaSQL:current_date):foo.r
						SeqScan customer
					Project foo.customer_id foo.r
						GetTempTable foo`,
	},
	{
		query: `with foo as (select * from customer) select f1.customer_id, f2.customer_id from foo f1, foo f2 where f1.store_id = f2.store_id`,
		// TODO push down predicates into with clause
		expect: `CreateTempTable 
					Project customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date
						SeqScan customer
					Project foo.customer_id foo.customer_id
						HashJoin InnerJoinType (ZetaSQL:$equal foo.store_id foo.store_id)
							GetTempTable foo
							GetTempTable foo`,
	},
	{
		query: `with foo as (select *, current_date() as r from customer) select f1.customer_id, f2.customer_id from foo f1, foo f2 where f1.r = f2.r`,
		// TODO push down predicates into with clause
		expect: `CreateTempTable 
					Project customer.customer_id customer.person_id customer.store_id customer.account_number customer.modified_date (ZetaSQL:current_date):foo.r
						SeqScan customer
					Project foo.customer_id foo.customer_id
						HashJoin InnerJoinType (ZetaSQL:$equal foo.r foo.r)
							GetTempTable foo
							GetTempTable foo`,
	},
	{
		query: `insert into person (person_id, first_name, last_name, modified_date) values (1, "Foo", "Bar", current_timestamp())`,
		expect: `Insert person person.person_id person.first_name person.last_name person.modified_date
					Values (0x1 "Foo" "Bar" (ZetaSQL:current_timestamp))
						TableFreeScan`,
	},
	{
		query: `insert into person (person_id, first_name, last_name, modified_date) values (1, "Foo", "Bar", (select current_timestamp()))`,
		expect: `Insert person person.person_id person.first_name person.last_name person.modified_date
					Values (0x1 "Foo" "Bar" $expr_subquery.$col1)
						Project (ZetaSQL:current_timestamp):$expr_subquery.$col1
							TableFreeScan`,
	},
	{
		query: `insert into person (person_id, modified_date) values (1, (select current_timestamp())), (2, (select current_timestamp()))`,
		expect: `Insert person person.person_id person.modified_date
					Values (0x1 $expr_subquery.$col1) (0x2 $expr_subquery.$col1)
						Project (ZetaSQL:current_timestamp):$expr_subquery.$col1 (ZetaSQL:current_timestamp):$expr_subquery.$col1
							TableFreeScan`,
	},
	{
		query: `update person set first_name = 'Foo' where person_id = 1`,
		expect: `Update person.first_name=$update.$col1
					Project "Foo":$update.$col1
						IndexScan (ZetaSQL:$equal person.person_id 1) person (person_id)`,
	},
	{
		query: `update person set first_name = (select last_name) where person_id = 1`,
		expect: `Update person.first_name=$update.$col1
					Project person.last_name:$update.$col1
						IndexScan (ZetaSQL:$equal person.person_id 1) person (person_id)`,
	},
	{
		query: `update customer set account_number = account_number + 1 from person where customer.person_id = person.person_id`,
		expect: `Update customer.account_number=$update.$col1
					Project (ZetaSQL:$add customer.account_number 0x1):$update.$col1
						HashJoin InnerJoinType (ZetaSQL:$equal customer.person_id person.person_id)
							SeqScan person
							SeqScan customer`,
	},
	{
		query: `update customer set account_number = (select person.person_id) from person where customer.person_id = person.person_id`,
		expect: `Update customer.account_number=$update.$col1
					Project person.person_id:$update.$col1
						HashJoin InnerJoinType (ZetaSQL:$equal customer.person_id person.person_id)
							SeqScan person
							SeqScan customer`,
	},
	{
		query: `update customer set account_number = 0 where person_id in (select person_id from person where first_name = 'Joe')`,
		expect: `Update customer.account_number=$update.$col1
					Project 0x0:$update.$col1
						HashJoin SemiJoinType (ZetaSQL:$equal customer.person_id person.person_id)
							Project person.person_id
								SeqScan (ZetaSQL:$equal person.first_name "Joe") person
							SeqScan customer`,
	},
	{
		query: `update customer set account_number = default where person_id = 1`,
		expect: `Update customer.account_number=default
					Project 
						IndexScan (ZetaSQL:$equal customer.person_id 1) customer (person_id)`,
	},
	{
		query: `delete customer where person_id = 1`,
		expect: `Delete customer
					IndexScan (ZetaSQL:$equal customer.person_id 1) customer (person_id)`,
	},
	{
		query: `delete person where person_id in (select person_id from customer)`,
		expect: `Delete person
					Project true:$mark.$in
						HashJoin SemiJoinType (ZetaSQL:$equal person.person_id customer.person_id)
							Project customer.person_id
								SeqScan customer
							SeqScan person`,
	},
	{
		query: `delete customer where person_id in (select person_id from customer where account_number = 0)`,
		// TODO need some way to disambiguate which customer table we are referring to in the delete.
		// SerializationId does not appear to be unique.
		// Right idea is probably to impute a pseudo-column representing the tuple id, and then reference that in the delete (and update) step.
		expect: `Delete customer
					Project true:$mark.$in
						NestedLoop SemiJoinType (ZetaSQL:$equal customer.person_id customer.person_id)
							Project customer.person_id
								SeqScan (ZetaSQL:$equal customer.account_number 0) customer
							SeqScan customer`,
	},
	{
		query:  `create table foo (person_id uint64 primary key, store_id uint64)`,
		expect: `ExecuteDML CreateTable foo (person_id uint64) (store_id uint64) (PrimaryKey 0)`,
	},
	{
		query: `create table foo (person_id uint64 primary key, store_id uint64) as select person_id, store_id from customer`,
		expect: `CreateTableAs CreateTable foo (person_id uint64) (store_id uint64) (PrimaryKey 0)
					Project customer.person_id:foo.person_id customer.store_id:foo.store_id
						SeqScan customer`,
	},
}

func TestOptimize(t *testing.T) {
	sql := zclient.MockZetaSql()
	schema, stats := AdventureWorks()
	only := false
	for _, tt := range optTests {
		only = only || tt.only
	}
	for _, tt := range optTests {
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
		var opt Optimizer
		if tt.rules != 0 {
			opt.rules = tt.rules
		} else {
			opt.rules = allRules
		}
		expr := Convert(resp.GetResolvedStatement())
		verbose = tt.verbose
		optimized, _ := opt.Optimize(expr, stats)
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
		verbose = false
	}
	if only {
		t.Error("not all tests were run")
	}
}
