package opt

import (
	"context"
	"strings"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

// Called by TestWithSql so we only launce ZetaSQL local service once
func testCalcite(t *testing.T) {
	var schema *zetasql.SimpleCatalogProto
	schema, globalStats = zclient.Calcite()
	for _, tt := range calciteTests {
		if tt.skip {
			continue
		}
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			t.Errorf("calcite:\n\tinput:\t\t%s\n\terror:\n\t\t%s", tt.query, err)
			return
		}
		var opt Optimizer
		expr := opt.Convert(resp.GetResolvedStatement())
		optimized, _ := opt.Optimize(expr)
		var s strings.Builder
		optimized.explain(&opt.ss, 2, &s)
		actual := s.String()
		tt.same = strings.ReplaceAll(tt.same, "\n", "\n")
		actual = strings.ReplaceAll(actual, "\n", "\n\t\t")
		tt.same = strings.ReplaceAll(tt.same, "\r", "")
		actual = strings.ReplaceAll(actual, "\r", "")
		tt.same = strings.TrimSpace(tt.same)
		actual = strings.TrimSpace(actual)
		if tt.same != actual {
			t.Errorf("calcite:\n\tinput:\t\t%s\n\texpected:\t%s\n\tactual:\t\t%s", tt.query, tt.same, actual)
		}
	}
}

const weakExpr = `case when e.sal < 11 then 11 else -1 * e.sal end`
const strongExpr = `case when e.sal < 11 then -1 * e.sal else e.sal end`

// These tests are adapted from the Calcite project
// https://github.com/apache/calcite/blob/87f8e34dcedd806a6ef64117caebb5a55f99e3d2/core/src/test/java/org/apache/calcite/test/RelOptRulesTest.java
var calciteTests = []struct {
	query, same, plan string
	skip              bool
}{
	// Convert union to union-all + distinct
	{
		query: `select * from dept union distinct select * from dept`,
		same:  `select distinct (select * from dept union all select * from dept)`,
	},
	// Convert outer to inner joins
	{
		query: `select * from dept left join emp on dept.deptno = emp.deptno where emp.deptno is not null and emp.sal > 100`,
		same:  `select * from dept join emp on dept.deptno = emp.deptno where emp.deptno is not null and emp.sal > 100`,
	},
	{
		query: `select 1 from dept d full outer join emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
		same:  `select 1 from dept d left join emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
	},
	{
		query: `select 1 from dept d full outer join emp e on d.deptno = e.deptno where e.sal > 100`,
		same:  `select 1 from dept d right join emp e on d.deptno = e.deptno where e.sal > 100`,
	},
	{
		query: `select 1 from dept d full outer join emp e on d.deptno = e.deptno where d.name = 'Charlie' and e.sal > 100`,
		same:  `select 1 from dept d join emp e on d.deptno = e.deptno where d.name = 'Charlie' and e.sal > 100`,
	},
	{
		query: `select 1 from dept d left outer join emp e on d.deptno = e.deptno where e.sal > 100`,
		same:  `select 1 from dept d join emp e on d.deptno = e.deptno where e.sal > 100`,
	},
	{
		query: `select 1 from dept d right outer join emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
		same:  `select 1 from dept d join emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
	},
	// Push predicate through aggregate
	{
		query: `select dname, c from (select name dname, count(*) as c from dept group by name) t where dname = 'Charlie'`,
		same:  `select dname, c from (select name dname, count(*) as c from dept group by name where dname = 'Charlie') t`,
	},
	{
		query: `select dept1.c1 from ( select dept.name as c1, count(*) as c2 from dept where dept.name > 'b' group by dept.name) dept1 where dept1.c1 > 'c' and (dept1.c2 > 30 or dept1.c1 < 'z')`,
		same:  `select dept1.c1 from ( select dept.name as c1, count(*) as c2 from dept where dept.name > 'b' and dept.name > 'c' group by dept.name) dept1 where (dept1.c2 > 30 or dept1.c1 < 'z')`,
	},
	// Pull expressions through joins
	{
		query: `select * from dept a join (select *, 1 from dept) b on a.name = b.name`,
		same:  `select *, 1 from dept a join dept b on a.name = b.name`,
	},
	{
		query: `select * from dept a left join (select name, 1 from dept) as b on a.name = b.name`,
		plan:  `TODO`,
	},
	{
		query: `select * from (select name, 1 from dept) as a right join dept b on a.name = b.name`,
		plan:  `TODO`,
	},
	{
		query: `select * from (select name, 1 from dept) a full join (select name, 1 from dept) as b on a.name = b.name`,
		plan:  `TODO`,
	},
	{
		query: `select * from dept a left join ( select name, deptno > 10 and cast(null as boolean) from dept) as b on a.name = b.name`,
		same:  `select *, b.deptno > 10 and cast(null as boolean) from dept a left join ( select name from dept) as b on a.name = b.name`,
	},
	// Push sort/limit through union
	{
		query: `select a.name from dept a union all select b.name from dept b order by name limit 10`,
		same:  `select name from (select name from dept order by name limit 10) union all (select name from dept order by name limit 10) order by name limit 10`,
	},
	{
		query: `select a.name from dept a union all select b.name from dept b order by name`,
		same:  `select name from (select name from dept order by name) union all (select name from dept order by name) order by name`,
	},
	{
		query: `select count(*) as c from emp where deptno = 10 group by deptno, sal order by deptno desc nulls last`,
		same:  `select count(*) as c from emp where deptno = 10 group by deptno, sal`,
	},
	{
		query: `select count(*) as c from emp where deptno = 10 group by deptno, sal order by deptno, sal desc nulls first`,
		same:  `select count(*) as c from emp where deptno = 10 group by deptno, sal order by sal desc nulls first`,
	},
	// Exist <=> Semijoin
	{
		query: `select * from dept where exists ( select * from emp where emp.deptno = dept.deptno and emp.sal > 100)`,
		same:  `select * from dept where deptno in (select deptno from emp where emp.sal > 100)`,
	},
	// Join <=> Semijoin
	{
		query: `select dept.* from dept join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		same:  `select * from dept where deptno in (select deptno from emp where sal > 100)`,
	},
	{
		query: `select dept.* from dept right join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		plan:  `TODO`,
	},
	{
		query: `select dept.* from dept full join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		plan:  `TODO`,
	},
	// Left join can be converted to semijoin and eliminated entirely
	{
		query: `select name from dept left join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		same:  `select name from dept`,
	},
	// Push filter through semijoin
	{
		query: `select * from ( select * from dept where dept.deptno in ( select emp.deptno from emp)) R where R.deptno <=10`,
		same:  `select * from ( select * from dept where dept.deptno in ( select emp.deptno from emp) and deptno <=10) R`,
	},
	// Distinct aggregates require us to do something like `grouping sets` internally
	{
		query: `select max(deptno), count(distinct ename) from emp`,
		same:  `select max(deptno), count(ename) from (select max(deptno), ename from emp group by ename)`,
	},
	{
		query: `select deptno, count(distinct ename) from emp group by deptno`,
		same:  `select deptno, count(ename) from (select distinct deptno, ename from emp) group by deptno`,
	},
	{
		query: `select deptno, count(distinct ename), sum(sal) from emp group by deptno`,
		same:  `select deptno, count(ename), sum(sal) from (select deptno, ename, sum(sal) sal from emp group by deptno, ename) group by deptno`,
	},
	{
		query: `select count(distinct deptno), sum(sal) from emp group by deptno`,
		same:  `select count(deptno), sum(sal) from (select deptno, sum(sal) sal from emp group by deptno)`,
	},
	{
		query: `select deptno, count(distinct ename), count(distinct job) from emp group by deptno`,
		plan:  `TODO`,
	},
	{
		query: `select count(distinct ename), count(distinct job) from emp`,
		plan:  `TODO`,
	},
	{
		query: `select emp.empno, count(*), avg(distinct dept.deptno) from emp emp inner join dept dept on emp.deptno = dept.deptno group by emp.empno`,
		plan:  `TODO`,
	},
	{
		query: `select name, sum(distinct cn), sum(distinct sm) from ( select name, count(dept.deptno) as cn,sum(dept.deptno) as sm from dept group by name) group by name`,
		plan:  `TODO`,
	},
	{
		query: `SELECT deptno, SUM(deptno), SUM(DISTINCT sal), MAX(deptno), MAX(comm) FROM emp GROUP BY deptno`,
		plan:  `TODO`,
	},
	{
		query: `SELECT deptno, COUNT(deptno), SUM(DISTINCT sal) FROM emp GROUP BY deptno`,
		plan:  `TODO`,
	},
	{
		query: `SELECT deptno, SUM(comm), MIN(comm), SUM(DISTINCT sal) FROM emp GROUP BY deptno`,
		plan:  `TODO`,
	},
	{
		query: `SELECT sal, SUM(comm), MIN(comm), SUM(DISTINCT sal) FROM emp GROUP BY sal`,
		plan:  `TODO`,
	},
	{
		query: `SELECT empno, SUM(distinct sal), MIN(sal), MIN(distinct sal), MAX(distinct sal), bit_and(distinct sal), bit_or(sal), count(distinct sal) from emp group by empno, deptno`,
		plan:  `TODO`,
	},
	{
		query: `SELECT sal, SUM(comm), AVG(DISTINCT comm), SUM(DISTINCT sal) FROM emp GROUP BY sal`,
		plan:  `TODO`,
	},
	// Push project through filter
	{
		query: `select empno + deptno from emp where sal = 10 * comm and upper(ename) = 'FOO'`,
		same:  `select * from (select empno + deptno, sal = 10 * comm and upper(ename) = 'FOO' as cond from emp) where cond`,
	},
	// Push filter through join
	{
		query: `select e.sal + b.comm from emp e inner join bonus b on e.ename = b.ename and e.deptno = 10`,
		same:  `select e.sal + b.comm from (select * from emp where e.deptno = 10) e inner join bonus b on e.ename = b.ename`,
	},

	{
		query: `SELECT e.empno FROM emp as e WHERE exists ( SELECT * FROM ( SELECT deptno * 2 AS twiceDeptno FROM dept) AS d WHERE e.deptno = d.twiceDeptno)`,
		same:  `SELECT e.empno FROM emp as e WHERE deptno in ( SELECT deptno * 2 AS twiceDeptno FROM dept)`,
	},
	// Push projection through join, if it's a strong expression, or it's an inner join
	{
		query: `select count(*), ` + weakExpr + ` from emp e inner join bonus b on e.ename = b.ename group by ` + weakExpr,
		same:  `select count(*), p from (select *, ` + weakExpr + ` from emp e) e inner join bonus b on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + strongExpr + ` from emp e inner join bonus b on e.ename = b.ename group by ` + strongExpr,
		same:  `select count(*), p from (select *, ` + strongExpr + ` from emp e) e inner join bonus b on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + weakExpr + ` from emp e left outer join bonus b on e.ename = b.ename group by ` + weakExpr,
		same:  `select count(*), p from (select *, ` + weakExpr + ` from emp e) e left outer join bonus b on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + weakExpr + ` from bonus b left outer join emp e on e.ename = b.ename group by ` + weakExpr,
		// Only the innards of the (weak) case expression can be pushed through the (outer) join, not the whole case expression
		plan: `TODO`,
	},
	{
		query: `select count(*), ` + strongExpr + ` from bonus b left outer join emp e on e.ename = b.ename group by ` + strongExpr,
		same:  `select count(*), p from bonus b left outer join (select *, ` + strongExpr + ` p from emp e) e on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + weakExpr + ` from emp e right outer join bonus b on e.ename = b.ename group by ` + weakExpr,
		// Only the innards of the (weak) case expression can be pushed through the (outer) join, not the whole case expression
		plan: `TODO`,
	},
	{
		query: `select count(*), ` + strongExpr + ` from emp e right outer join bonus b on e.ename = b.ename group by ` + strongExpr,
		same:  `select count(*), p from (select *, ` + strongExpr + ` p from emp e) e right outer join bonus b on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + weakExpr + ` from bonus b right outer join emp e on e.ename = b.ename group by ` + weakExpr,
		same:  `select count(*), p from bonus b right outer join (select *, ` + strongExpr + ` p from emp e) e on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + strongExpr + ` from bonus b right outer join emp e on e.ename = b.ename group by ` + strongExpr,
		same:  `select count(*), p from bonus b right outer join (select *, ` + strongExpr + ` p from emp e) e on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + weakExpr + ` from emp e full outer join bonus b on e.ename = b.ename group by ` + weakExpr,
		same:  `select count(*), p from (select *, ` + strongExpr + ` p from emp e) e full outer join bonus b on e.ename = b.ename group by p`,
	},
	{
		query: `select count(*), ` + strongExpr + ` from emp e full outer join bonus b on e.ename = b.ename group by ` + strongExpr,
		// Only the innards of the (weak) case expression can be pushed through the (outer) join, not the whole case expression
		plan: `TODO`,
	},
	// Push project through set operations
	{
		query: `select sal from (select * from emp e1 union all select * from emp e2)`,
		same:  `select sal from (select sal from emp e1 union all select sal from emp e2)`,
	},
	{
		query: `select r1.sal from (select * from emp e1 union all select * from emp e2) r1, emp r2`,
		same:  `select r1.sal from (select sal from emp e1 union all select sal from emp e2) r1, emp r2`,
	},
	{
		query: `select r1.sal from emp r1, (select * from emp e1 union all select * from emp e2) r2`,
		// We actually don't need *anything* from r2
		same: `select r1.sal from emp r1, (select sal from emp e1 union all select sal from emp e2) r2`,
	},
	// Push project through join
	{
		query: `select d.name as dname,e.ename as ename from emp e inner join dept d on e.deptno=d.deptno where d.name='Propane'`,
		same:  `select d.name as dname,e.ename as ename from emp e inner join (select * from dept where d.name='Propane') d on e.deptno=d.deptno`,
	},
	// Eliminate redundant filters
	{
		query: `select name from ( select * from dept where deptno = 10) where deptno = 10`,
		same:  `select name from ( select * from dept where deptno = 10)`,
	},
	{
		query: `select * from ( select d.deptno, e.ename from emp as e join dept as d on e.deptno = d.deptno and d.deptno = 10) where deptno = 10`,
		same:  `select * from ( select d.deptno, e.ename from emp as e join dept as d on e.deptno = d.deptno and d.deptno = 10)`,
	},
	{
		query: `select * from (select * from emp e1 left outer join dept d on e1.deptno = d.deptno where d.deptno > 3) where ename LIKE 'bar'`,
		// You can't push `d.deptno > 3` down to dept because it's a left join
		plan: `TODO`,
	},
	// Reduce dumb expressions
	{
		query: `select count(1) from emp where cast(null as int32) = 1`,
		same:  `select count(1) from emp where false`,
	},
	{
		query: `select count(1) from emp where case deptno when 20 then 2 when 10 then 1 else 3 end = 1`,
		same:  `select count(1) from emp where deptno = 10`,
	},
	{
		query: `select count(1) from emp where case deptno when 20 then 2 when 10 then 1 else cast(null as int32) end = 1`,
		same:  `select count(1) from emp where deptno = 10`,
	},
	{
		query: `select count(1) from emp where case deptno when 30 then 1 when 20 then 2 when 10 then 1 when 30 then 111 else 0 end = 1`,
		same:  `select count(1) from emp where deptno = 30 or deptno = 10`,
	},
	{
		query: `select * from ( select * from ( select cast(null as int32) as n from emp) where n is null and n is null) where n is null`,
		same:  `select cast(null as int32) as n from emp`,
	},
	// Join order
	{
		query: `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno`,
		plan:  `TODO`,
	},
	{
		query: `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno and d.name = 'foo'`,
		plan:  `TODO`,
	},
	// More expression simplification
	{
		query: `select case when false then cast(2.1 as float) else cast(1 as int32) end as newcol from emp`,
		// 1 has type float now because of case
		same: `select cast(1 as float) as newcol from emp`,
	},
	{
		query: `select empno + case when 'a' = 'a' then 1 else null end as newcol from emp`,
		same:  `select empno + 1 as newcol from emp`,
	},
	{
		query: `select empno from emp where empno=10 and empno is null`,
		same:  `select empno from emp where false`,
	},
	{
		query: `select empno from emp where empno=10 and empno is not null`,
		same:  `select empno from emp where empno=10`,
	},
	{
		query: `select empno from emp where empno=10 and not(empno=10)`,
		same:  `select empno from emp where false`,
	},
	{
		query: `select empno from emp where empno>10 and empno<=10`,
		same:  `select empno from emp where false`,
	},
	{
		query: `select empno from emp where case when sal > 1000 then empno else sal end = 1`,
		same:  `select empno from emp where sal > 1000 and empno = 1 or sal = 1`,
	},
	// Joins involving empty relations
	{
		query: `select * from ( select * from emp where false) as e join dept as d on e.deptno = d.deptno`,
		same:  `select * from emp, dept where false`,
	},
	{
		query: `select * from ( select * from emp where false) e left join dept d on e.deptno = d.deptno`,
		same:  `select * from emp, dept where false`,
	},
	{
		query: `select * from ( select * from emp where false) e right join dept d on e.deptno = d.deptno`,
		same:  `select * from emp, dept where false`,
	},
	{
		query: `select * from emp where false order by deptno`,
		same:  `select * from emp where false`,
	},
	{
		query: `select * from emp order by deptno limit 0`,
		same:  `select * from emp where false`,
	},
	{
		query: `select sum(empno) from emp where false group by deptno`,
		same:  `select cast(null as int32) from emp where false`,
	},
	{
		query: `select sum(empno) from emp where false`,
		same:  `select cast(null as int32) from emp where false`,
	},
	{
		query: `select count(*), sum(empno) from emp where false`,
		same:  `select cast(0 as int32), cast(null as int32) from emp where false`,
	},
	{
		query: `select ename, sal, deptno from ( select ename, sal, deptno from emp where sal > 5000)group by ename, sal, deptno`,
		same:  `select ename, sal, deptno from group by ename, sal, deptno where sal > 5000`,
	},
	{
		query: `select 2, deptno, job from emp as e1 union all select 2, deptno, job from emp as e2`,
		same:  `select 2, * from (select deptno, job from emp as e1 union all select deptno, job from emp as e2)`,
	},
	{
		query: `select 2, 3 from emp as e1 union all select 2, 3 from emp as e2`,
		same:  `select 2, 3 from (select * from emp as e1 union all select * from emp as e2)`,
	},
	{
		query: `select x, sum(z), y from ( select deptno as x, empno as y, sal as z, sal * 2 as zz from emp) group by x, y`,
		same:  `select deptno as x, sum(sal), empno as y from group by x, y`,
	},
	{
		query: `select deptno, job from (select deptno, job from emp as e1 group by deptno,job union all select deptno, job from emp as e2 group by deptno,job) group by deptno,job`,
		same:  `select deptno, job from (select deptno, job from emp as e1 union all select deptno, job from emp as e2) group by deptno,job`,
	},
	{
		query: `select job, c from (select job, deptno c from emp as e1 group by job, deptno union all select job, deptno from emp as e2 group by job, deptno) group by job, c`,
		// Only one of the aggregations can be pulled through the union
		plan: `TODO`,
	},
	{
		query: `select 1 from emp d inner join emp e on d.deptno = e.deptno where e.deptno > 7`,
		same:  `select 1 from (select * from emp where deptno > 7) d inner join (select * from emp where deptno > 7) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from (select * from emp where deptno > 7) d inner join emp e on d.deptno = e.deptno`,
		same:  `select 1 from (select * from emp where deptno > 7) d inner join (select * from emp where deptno > 7) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from (select deptno, count(*) from emp where deptno > 7 group by deptno) d inner join emp e on d.deptno = e.deptno`,
		same:  `select 1 from (select deptno, count(*) from emp where deptno > 7 group by deptno) d inner join (select * from emp where deptno > 7) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from (select deptno from emp where deptno > 7 union all select deptno from emp where deptno > 10) d inner join emp e on d.deptno = e.deptno`,
		same:  `select 1 from (select deptno from emp where deptno > 7 union all select deptno from emp where deptno > 10) d inner join (select * from emp where deptno > 7 or deptno > 10) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from emp d inner join emp e on d.deptno = e.deptno inner join emp f on e.deptno = f.deptno where d.deptno > 7`,
		same:  `select 1 from (select * from emp where d.deptno > 7) d inner join (select * from emp where d.deptno > 7) e on d.deptno = e.deptno inner join (select * from emp where d.deptno > 7) f on e.deptno = f.deptno`,
	},
	{
		query: `select 1 from (select deptno, count(*) from emp where deptno > 7 group by deptno) d inner join emp e on d.deptno = e.deptno inner join emp f on e.deptno = f.deptno`,
		same:  `select 1 from (select deptno, count(*) from emp where deptno > 7 group by deptno) d inner join (select * from emp where deptno > 7) e on d.deptno = e.deptno inner join (select * from emp where deptno > 7) f on e.deptno = f.deptno`,
	},
	{
		query: `select 1 from emp d left outer join emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		same:  `select 1 from (select * from emp where deptno > 7) d left outer join (select * from emp where deptno > 7) e on d.deptno = e.deptno where e.deptno > 9`,
	},
	{
		query: `select 1 from emp d right outer join emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		same:  `select 1 from (select * from emp where deptno > 9) d right outer join (select * from emp where deptno > 9) e on d.deptno = e.deptno where d.deptno > 7`,
	},
	{
		query: `select 1 from emp d full outer join emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		// Neither predicate can be pushed through a full outer join
		plan: `TODO`,
	},
	{
		query: `select 1 from (select comm as deptno from emp where deptno > 7) d inner join emp e on d.deptno = e.deptno`,
		// Can't pull up predicate because we are filtering on deptno, not `comm as deptno`
		plan: `TODO`,
	},
	{
		query: `select 1 from (select comm as deptno from emp where comm > 7) d inner join emp e on d.deptno = e.deptno`,
		// This time we are actually filtering on comm
		same: `select 1 from (select comm as deptno from emp where comm > 7) d inner join (select * from emp where deptno > 7) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from emp d inner join emp e on d.deptno = e.deptno where d.deptno in (7, 9) or d.deptno > 10`,
		same:  `select 1 from (select * from emp where deptno in (7, 9) or deptno > 10) d inner join (select * from emp where deptno in (7, 9) or deptno > 10) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from emp d inner join emp e on d.deptno = e.deptno where d.deptno in (7, 9) or d.comm > 10`,
		// Can't pull up because of `or`
		plan: `TODO`,
	},
	{
		query: `select 1 from (
					select deptno from emp where deptno > 7 union all 
					select deptno from emp where deptno > 10 union all 
					select deptno from emp where deptno > 1) d 
				inner join emp e on d.deptno = e.deptno`,
		same: `select 1 from (
					select deptno from emp where deptno > 7 union all 
					select deptno from emp where deptno > 10 union all 
					select deptno from emp where deptno > 1) d 
				inner join (select * from emp where deptno > 7 or deptno > 10 or deptno > 1) e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from (
					select empno, deptno from emp where deptno > 7 or empno < 10 union all 
					select empno, deptno from emp where deptno > 10 or empno < deptno union all 
					select empno, deptno from emp where deptno > 1) d 
				inner join emp e on d.deptno = e.deptno`,
		// Selectivity of deptno > 7 or empno < 10 or deptno > 10 or empno < deptno or deptno > 1 is so low it's not worth it
		plan: `TODO`,
	},
	{
		query: `select d.deptno, e.deptno 
				from (select deptno from emp where deptno < 4) d 
				inner join (select deptno from emp where deptno > 7 union all select deptno from emp) e on d.deptno = e.deptno`,
		// `where deptno < 4` can be put onto union but it can't be pushed all the way down through union
		plan: `TODO`,
	},
	{
		query: `select 1 from emp d inner join emp e on d.deptno = e.deptno where 1 = 1`,
		same:  `select 1 from emp d inner join emp e on d.deptno = e.deptno`,
	},
	{
		query: `select 1 from emp d 
				inner join emp e on d.deptno = e.deptno 
				where d.deptno > 7 and e.sal = e.deptno and d.comm = d.deptno and d.comm + d.deptno > d.comm/2`,
		same: `select 1 from (select * from emp where deptno > 7 and comm = deptno and comm + deptno > comm/2) d 
				inner join (select * from emp where deptno > 7 and sal = deptno) e on d.deptno = e.deptno`,
	},
	{
		query: `select * from (select * from emp where deptno = 10) where deptno + 5 > empno`,
		same:  `select * from emp where deptno = 10 and 15 > empno`,
	},
	{
		query: `select * from (select * from emp where deptno > 10) where empno > 3 and deptno > 5`,
		same:  `select * from emp where deptno > 10 and empno > 3 and deptno > 5`,
	},
	{
		query: `select * from (select * from emp where empno = 10) as e left join dept as d on e.empno = d.deptno`,
		same:  `select * from (select * from emp where empno = 10) as e left join (select * from dept where deptno = 10) as d`,
	},
	{
		query: `select * from (select * from emp where empno = 10) as e join dept as d on e.empno = d.deptno and e.deptno + e.empno = d.deptno + 5`,
		same:  `select * from (select * from emp where empno = 10) as e join (select * from dept where deptno = 10) as d on e.deptno + 10 = 10 + 5`,
	},
	{
		query: `SELECT e1.empno 
				FROM emp e1, dept d1 
				where e1.deptno = d1.deptno 
				and e1.deptno < 10 and d1.deptno < 15 and e1.sal > (select avg(sal) from emp e2 where e1.empno = e2.empno)`,
		same: `SELECT e1.empno 
				FROM emp e1, dept d1, (select empno, avg(sal) sal from emp group by empno) e2 
				where e1.deptno = d1.deptno and e1.empno = e2.empno
				and e1.deptno < 10 and d1.deptno < 15 and e1.sal > e2.sal`,
	},
	{
		query: `select ename, sal from (select '1', ename, sal from emp where ename = 'John') subq group by ename, sal`,
		same:  `select 'John' ename, sal from emp where ename = 'John' group by sal`,
	},
	{
		query: `select e.job,d.name from (select * from emp where ename = 'A') as e join dept as d on e.job = d.name group by e.job,d.name`,
		same:  `select e.job,d.name from (select distinct job from emp where ename = 'A') as e join (select distinct name from dept) as d on e.job = d.name`,
	},
	{
		query: `select e.ename from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name group by e.ename`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select d.ename from (select * from emp where ename = 'A') as e left outer join emp as d on e.job = d.job group by d.ename`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.ename, d.mgr from (select * from emp where ename = 'A') as e left outer join emp as d on e.job = d.job group by e.ename,d.mgr`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.job from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name group by e.job`,
		same:  `select e.job from (select distinct job from emp where ename = 'A') as e left outer join (select distinct name from dept) as d on e.job = d.name`,
	},
	{
		query: `select d.name from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name group by d.name`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.job,d.name from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name group by e.job,d.name`,
		same:  `select e.job,d.name from (select distinct job from emp where ename = 'A') as e left outer join (select distinct name from dept) as d on e.job = d.name`,
	},
	{
		query: `select e.job from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select d.name from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by d.name`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.job, d.name from (select * from emp where ename = 'A') as e left outer join dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job, d.name`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select count(e.ename) from (select * from emp where empno = 10) as e left outer join emp as d on e.job = d.job group by e.ename,d.mgr`,
		// Can't push down aggregate not involved in join
		plan: `TODO`,
	},
	{
		query: `select e.empno,d.deptno from (select * from emp where empno = 10) as e left outer join dept as d on e.empno < d.deptno group by e.empno,d.deptno`,
		// Can't push down aggregate not involved in join
		plan: `TODO`,
	},
	{
		query: `select e.job from (select * from emp where ename = 'A') as e right outer join dept as d on e.job = d.name group by e.job`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.job from (select * from emp where ename = 'A') as e full outer join dept as d on e.job = d.name group by e.job`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.mgr, d.mgr from emp as e full outer join emp as d on e.mgr = d.mgr group by d.mgr, e.mgr`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.ename, d.mgr from (select * from emp where ename = 'A') as e full outer join emp as d on e.job = d.job group by e.ename,d.mgr`,
		// Need two levels of aggregation because of outer join
		plan: `TODO`,
	},
	{
		query: `select e.job from (select * from emp where ename = 'A') as e full outer join dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job`,
		// Can't push down aggregate through outer join
		plan: `TODO`,
	},
	{
		query: `select e.job,d.name from (select * from emp where ename = 'A') as e join dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job,d.name`,
		// Need two levels of aggregation for some reason --- predicates?
		plan: `TODO`,
	},
	{
		query: `select e.empno,d.deptno from (select * from emp where empno = 10) as e join dept as d on e.empno < d.deptno group by e.empno,d.deptno`,
		// Can't push down aggregate through non-equi join
		plan: `TODO`,
	},
	{
		query: `select e.deptno from emp as e join dept as d on e.deptno = d.deptno group by e.deptno`,
		same:  `select e.deptno from (select distinct deptno from emp) as e join (select distinct deptno from dept) as d on e.deptno = d.deptno`,
	},
	{
		query: `select e.deptno, d.deptno from emp as e join dept as d on e.deptno = d.deptno group by e.deptno, d.deptno`,
		same:  `select e.deptno, d.deptno from (select distinct deptno from emp) as e join (select distinct deptno from dept) as d on e.deptno = d.deptno`,
	},
	{
		query: `select * from emp d join emp e on e.deptno = d.deptno and d.deptno not in (4, 6)`,
		same:  `select * from (select * from emp where deptno not in (4, 6)) d join (select * from emp where deptno not in (4, 6)) e on e.deptno = d.deptno`,
	},
	{
		query: `select sum(B.sal) 
				from emp as A 
				join (select distinct sal from emp) as B on A.sal=B.sal`,
		same: `select sum(B.sal * ct)
				from (select sal, count(*) as ct from emp group by sal) as A 
				join (select distinct sal from emp) as B on A.sal=B.sal`,
	},
	{
		query: `select A.job, B.mgr, A.deptno, max(B.hiredate1) as hiredate1, sum(B.comm1) as comm1 
				from emp as A 
				join (select mgr, sal, max(hiredate) as hiredate1, sum(comm) as comm1 from emp group by mgr, sal) as B on A.sal=B.sal 
				group by A.job, B.mgr, A.deptno`,
		same: `select A.job, B.mgr, A.deptno, max(B.hiredate1) as hiredate1, sum(B.comm1 * ct) as comm1 
				from (select job, deptno, sal, count(*) as ct from emp) as A 
				join (select mgr, sal, max(hiredate) as hiredate1, sum(comm) as comm1 from emp group by mgr, sal) as B on A.sal=B.sal 
				group by A.job, B.mgr, A.deptno`,
	},
	{
		query: `select e.job,sum(sal) 
				from (select * from emp where ename = 'A') as e 
				join dept as d on e.job = d.name 
				group by e.job,d.name`,
		same: `select e.job, e.sal*d.ct
				from (select job, sum(sal) as sal from emp where ename = 'A') as e 
				join (select name, count(*) as ct from dept group by name) as d on e.job = d.name 
				group by e.job,d.name`,
	},
	{
		query: `select sum(sal) 
				from (select * from emp where ename = 'A') as e 
				join dept as d on e.job = d.name`,
		same: `select if(d.ct = 0, null, e.sal * d.ct)
				from (select job, sum(sal) as sal from emp where ename = 'A') as e 
				join (select name, count(*) as ct from dept) as d on e.job = d.name`,
	},
	{
		query: `select 
					e.job, 
					min(sal) as min_sal, 
					min(e.deptno) as min_deptno, 
					sum(sal) + 1 as sum_sal_plus, 
					max(sal) as max_sal, 
					sum(sal) as sum_sal_2, 
					count(sal) as count_sal, 
					count(mgr) as count_mgr 
				from emp as e 
				join dept as d on e.job = d.name 
				group by e.job,d.name`,
		same: `select 
					e.job, 
					min_sal as min_sal, 
					min_deptno as min_deptno, 
					sum_sal * ct + 1 as sum_sal_plus, 
					max_sal as max_sal, 
					sum_sal * ct as sum_sal_2, 
					count_sal * ct as count_sal, 
					count_mgr * ct as count_mgr 
				from (select 
						min(sal) as min_sal, 
						min(deptno) as min_deptno, 
						sum(sal) as sum_sal, 
						max(sal) as max_sal, 
						count(sal) as count_sal, 
						count(mgr) as count_mgr
					from emp group by job) as e 
				join (select name, count(*) as ct from dept) as d on e.job = d.name`,
	},
	{
		query: `select d.name, sum(sal) as sum_sal, count(*) as c 
				from emp as e 
				join (select distinct name from dept) as d on e.job = d.name 
				group by d.name`,
		same: `select d.name, sum_sal, c
				from (select job, sum(sal) as sum_sal, count(*) as c from emp group by job) as e 
				join (select distinct name from dept) as d on e.job = d.name`,
	},
	{
		query: `select count(*) from emp join dept on job = name`,
		same:  `select c1*c2 from (select job, count(*) as c1 from emp group by job) join (select name, count(*) as c2 from dept group by name) on job = name`,
	},
	{
		query: `select count(*) volume, sum(C1.sal) C1_sum_sal 
				from (select sal, ename from emp where 1=2) C1 
				inner join (select ename from emp) C2 on C1.ename = C2.ename`,
		same: `select sum(ct) volume, sum(C1.sal * ct) C1_sum_sal 
				from (select sal, ename from emp where 1=2) C1 
				inner join (select ename, count(*) ct from emp group by ename) C2 on C1.ename = C2.ename`,
	},
	{
		query: `select count(distinct sal) from emp join dept on job = name`,
		// Can't push count-distinct through join
		plan: `TODO`,
	},
	{
		query: `select deptno c, min(y), max(z) z, sum(r), sum(m) n, sum(x) sal 
				from ( select deptno, ename, sum(sal) x, max(sal) z, min(sal) y, count(hiredate) m, count(mgr) r from emp group by deptno, ename) t 
				group by deptno`,
		same: `select deptno c, min(sal), max(sal) z, count(mgr), count(hiredate) n, sum(sal) sal 
				from emp
				group by deptno`,
	},
	{
		query: `select deptno, sum(x) from ( select ename, deptno, count(distinct sal) x from emp group by deptno, ename) t group by deptno`,
		// Can't combine sum and count(distinct)
		plan: `TODO`,
	},
	{
		query: `select deptno, avg(x) from ( select mgr, deptno, avg(sal) x from emp group by deptno, mgr) t group by deptno`,
		// Can't combine avg with avg
		plan: `TODO`,
	},
	{
		query: `select sum(x) from ( select mgr, deptno, count(sal) x from emp group by deptno, mgr) t`,
		// Can't combine aggregate when top has no group key and bottom is a count
		plan: `TODO`,
	},
	{
		query: `select sum(x) x, min(y) z from ( select sum(sal) x, min(sal) y from emp)`,
		same:  `select sum(sal) x, min(sal) z from emp`,
	},
	{
		query: `select empno, sum(sal), min(sal), max(sal), bit_and(distinct sal), bit_or(sal), count(distinct sal) from emp group by empno, deptno`,
		// We can remove aggregates because empno is unique and all aggregate functions are splittable
		same: `select empno, sal, sal, sal, sal, sal, 1 from emp`,
	},
	{
		query: `select distinct empno, deptno from emp`,
		// empno is distinct
		same: `select empno, deptno from emp`,
	},
	{
		query: `select empno, count(mgr) from emp group by empno, deptno`,
		same:  `select empno, ifnull(mgr, 0) from emp`,
	},
	{
		query: `select empno, max(sal), avg(sal) from emp group by empno, deptno`,
		// Should not remove aggregate because avg is not splittable
		plan: `TODO`,
	},
	{
		query: `select deptno, max(sal) from emp group by deptno`,
		// Should not remove aggregate because deptno is not unique
		plan: `TODO`,
	},
	{
		query: `select mgr, sum(sum_sal) from (select mgr, deptno, sum(sal) sum_sal from emp group by mgr, deptno) where deptno=100 group by mgr`,
		// Filtering on deptno=100 makes inner relation unique on mgr, so we can skip the second layer of aggregation
		same: `select mgr, sum_sal from (select mgr, deptno, sum(sal) sum_sal from emp group by mgr, deptno) where deptno=100`,
	},
	{
		query: `select distinct e.deptno from emp e left outer join dept d on e.deptno = d.deptno`,
		plan:  `select distinct deptno from emp`,
	},
	{
		query: `select e.deptno, count(distinct e.job) from emp e left outer join dept d on e.deptno = d.deptno group by e.deptno`,
		same:  `select e.deptno, count(distinct e.job) from emp e group by e.deptno`,
	},
	{
		query: `select e.deptno, count(distinct d.name) from emp e left outer join dept d on e.deptno = d.deptno group by e.deptno`,
		// Can't remove join because that's what we're counting distinct of
		plan: `TODO`,
	},
	{
		query: `select distinct d.deptno from emp e right outer join dept d on e.deptno = d.deptno`,
		same:  `select distinct deptno from dept`,
	},
	{
		query: `select d.deptno, count(distinct d.name) from emp e right outer join dept d on e.deptno = d.deptno group by d.deptno`,
		same:  `select deptno, count(distinct name) from dept group by deptno`,
	},
	{
		query: `select d.deptno, count(distinct e.job) from emp e right outer join dept d on e.deptno = d.deptno group by d.deptno`,
		// Can't simplify because of outer join
		plan: `TODO`,
	},
	{
		query: `select * from emp e left join ( select * from dept d) d on e.deptno = d.deptno order by sal limit 10`,
		same:  `select * from (select * from emp order by sal limit 10) e left join ( select * from dept d) d on e.deptno = d.deptno order by sal limit 10`,
	},
	{
		query: `select * from emp e left join ( select * from dept) d on e.deptno = d.deptno order by sal, name limit 10`,
		// Cannot be pushed down
		plan: `TODO`,
	},
	{
		query: `select * from emp e right join ( select * from dept d) d on e.deptno = d.deptno order by name`,
		// Cannot be pushed down into right join
		plan: `TODO`,
	},
	{
		query: `select * from emp e right join ( select * from dept d) d on e.deptno = d.deptno limit 10`,
		same:  `select * from emp e right join ( select * from dept d limit 10) d on e.deptno = d.deptno limit 10`,
	},
	{
		query: `select d.deptno, empno from dept d right join emp e using (deptno) limit 10 offset 2`,
		same:  `select d.deptno, empno from dept d right join (select * from emp limit 10 offset 2) e using (deptno) limit 10 offset 2`,
	},
	{
		query: `select count(*) as c from emp where deptno = 10 group by deptno, sal`,
		same:  `select count(*) as c from emp where deptno = 10 group by sal`,
	},
	{
		query: `select count(*) as c from emp where deptno = 10 group by deptno`,
		// Reduction is not possible because deptno is the only key
		plan: `TODO`,
	},
	{
		query: `select job from emp where sal is null and job = 'Clerk' group by sal, job having count(*) > 3`,
		same:  `select 'Clerk' as job from emp where sal is null and job = 'Clerk' group by sal having count(*) > 3`,
	},
	{
		query: `select hiredate from emp where sal is null and hiredate = current_timestamp group by sal, hiredate having count(*) > 3`,
		// hiredate can't be removed from group by because current_timestamp is not a constant
		plan: `TODO`,
	},
	{
		query: `select empno from emp left join dept on emp.deptno in (select deptno from emp where empno < 20)`,
	},
	{
		query: `select empno from emp left join dept on exists (select deptno from emp where empno < 20)`,
	},
	{
		query: `select * from emp where EXISTS ( select * from emp e where emp.deptno = e.deptno)`,
	},
	{
		query: `select * from emp where EXISTS ( select * from emp e where emp.deptno = e.deptno) AND NOT EXISTS ( select * from emp ee where ee.job = emp.job AND ee.sal=34)`,
	},
	{
		query: `select * from emp WHERE job in ( select job from emp ee where ee.sal=34)AND EXISTS ( select * from emp e where emp.deptno = e.deptno)`,
	},
	{
		query: `select sal from emp where empno IN ( select deptno from dept where emp.job = dept.name) AND empno IN ( select empno from emp e where emp.ename = e.ename)`,
	},
	{
		query: `select deptno, (select min(1) from emp where empno > d.deptno) as i0, (select min(0) from emp where deptno = d.deptno and ename = 'SMITH') as i1 from dept as d`,
	},
	{
		query: `select empno from emp as e join dept as d using (deptno) where e.sal in ( select e2.sal from emp as e2 where e2.deptno > e.deptno)`,
	},
	{
		query: `select sal from emp where empno IN ( select deptno from dept where emp.job = dept.name)`,
	},
	{
		query: `select ename from ( select ename, deptno, sal + 1 as salPlus from emp) as e where deptno in ( select deptno from emp where sal + 1 = e.salPlus)`,
	},
	{
		query: `select name from ( select name, deptno, deptno - 10 as deptnoMinus from dept) as d where deptno in ( select deptno from emp where sal + 1 = d.deptnoMinus)`,
	},
	{
		query: `select empno from emp as e where sal = ( select max(sal) from emp e2 where e2.empno = e.empno)`,
	},
	{
		query: `select * from emp_b as e where extract(year from birthdate) = 2014`,
	},
	{
		query: `select * from emp_b as e where extract(year from birthdate) = 2014 and extract(month from birthdate) = 4`,
	},
	{
		query: `select * from emp where MGR > 0 and case when MGR > 0 then deptno / MGR else null end > 1`,
	},
	{
		query: `select name, max(name), avg(deptno), min(name) from dept group by name`,
	},
	{
		query: `select name, max(name), avg(deptno), min(name) from dept group by name`,
	},
	{
		query: `select name, sum(deptno) from dept group by name`,
	},
	{
		query: `select name, stddev_pop(deptno), avg(deptno), var_pop(deptno) from dept group by name`,
	},
	{
		query: `select name, stddev_pop(deptno), avg(deptno), var_pop(deptno) from dept group by name`,
	},
	{
		query: `select name, stddev_pop(deptno), avg(deptno), stddev_samp(deptno), var_pop(deptno), var_samp(deptno) from dept group by name`,
	},
	{
		query: `select * from emp join dept on emp.deptno = dept.deptno order by sal`,
	},
	{
		query: `select * from emp e join ( select * from dept d) d on e.deptno = d.deptno order by sal limit 10`,
	},
	{
		query: `select * from emp e join dept d on e.deptno = d.deptno order by e.sal,d.name`,
	},
	{
		query: `select * from dept d where d.deptno in (select e.deptno from emp e) order by d.deptno`,
	},
	{
		query: `select * from dept d where d.deptno in (select e.deptno from emp e) order by d.deptno limit 10 offset 2`,
	},
	{
		query: `SELECT e1.empno FROM emp e1, dept d1 where e1.deptno = d1.deptno and e1.deptno < 10 and d1.deptno < 15 and e1.sal > (select avg(sal) from emp e2 where e1.empno = e2.empno) order by e1.empno`,
	},
	{
		query: `select ename from emp where sal > cast (100.0 as numeric)`,
	},
	{
		query: `select sum(distinct deptno), count(distinct deptno), max(deptno) from emp`,
	},
	{
		query: `select sum(distinct deptno), count(distinct deptno), min(deptno) from emp`,
	},
	{
		query: `select sum(distinct deptno), count(distinct deptno), bit_and(deptno) from emp`,
	},
	{
		query: `select sum(distinct deptno), count(distinct deptno), bit_or(deptno) from emp`,
	},
}
