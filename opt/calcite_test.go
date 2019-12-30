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
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.query}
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
		tt.expect = strings.ReplaceAll(tt.expect, "\n", "\n")
		actual = strings.ReplaceAll(actual, "\n", "\n\t\t")
		tt.expect = strings.ReplaceAll(tt.expect, "\r", "")
		actual = strings.ReplaceAll(actual, "\r", "")
		tt.expect = strings.TrimSpace(tt.expect)
		actual = strings.TrimSpace(actual)
		if tt.expect != actual {
			t.Errorf("calcite:\n\tinput:\t\t%s\n\texpected:\t%s\n\tactual:\t\t%s", tt.query, tt.expect, actual)
		}
	}
}

// These tests are adapted from the Calcite project
// https://github.com/apache/calcite/blob/87f8e34dcedd806a6ef64117caebb5a55f99e3d2/core/src/test/java/org/apache/calcite/test/RelOptRulesTest.java
var calciteTests = []struct{ query, expect string }{
	{
		query:  `select * from (select (case when sal > 1000 then null else false end) as caseCol from emp) where NOT(caseCol)`,
		expect: ``,
	},
	{
		query:  `select sal from emp where case when (sal = 1000) then (case when sal = 1000 then null else 1 end is null) else (case when sal = 2000 then null else 1 end is null) end is true`,
		expect: ``,
	},
	{
		query:  `select * from emp where (empno, deptno) in ( select empno, deptno from ( select empno, deptno from emp group by empno, deptno)) or deptno < 40 + 60`,
		expect: ``,
	},
	{
		query:  `select sal from emp where case when sal = 1000 then null else 1 end is null OR case when sal = 2000 then null else 1 end is null`,
		expect: ``,
	},
	{
		query:  `SELECT CASE WHEN 1=2 THEN cast((values(1)) as integer) ELSE 2 end from (values(1))`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, ename, CASE WHEN 1=2 THEN substring(ename, 1, cast(2 as int)) ELSE NULL end from emp group by deptno, ename, case when 1=2 then substring(ename,1, cast(2 as int)) else null end`,
		expect: ``,
	},
	{
		query:  `select count(*) over(partition by empno order by sal) as count1, count(*) over(partition by deptno order by sal) as count2, sum(deptno) over(partition by empno order by sal) as sum1, sum(deptno) over(partition by deptno order by sal) as sum2 from emp`,
		expect: ``,
	},
	{
		query:  `select * from dept union select * from dept`,
		expect: ``,
	},
	{
		query:  `select 1 from emp inner join dept on emp.deptno=dept.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from emp inner join dept on emp.deptno=dept.deptno and emp.ename is not null`,
		expect: ``,
	},
	{
		query:  `select 1 from emp inner join dept on emp.deptno = dept.deptno`,
		expect: ``,
	},
	{
		query:  `select * from dept left join emp on dept.deptno = emp.deptno where emp.deptno is not null and emp.sal > 100`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d full outer join sales.emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d full outer join sales.emp e on d.deptno = e.deptno where e.sal > 100`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d full outer join sales.emp e on d.deptno = e.deptno where d.name = 'Charlie' and e.sal > 100`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d left outer join sales.emp e on d.deptno = e.deptno where e.sal > 100`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d right outer join sales.emp e on d.deptno = e.deptno where d.name = 'Charlie'`,
		expect: ``,
	},
	{
		query:  `select dname, c from (select name dname, count(*) as c from dept group by name) t where dname = 'Charlie'`,
		expect: ``,
	},
	{
		query:  `select dept1.c1 from ( select dept.name as c1, count(*) as c2 from dept where dept.name > 'b' group by dept.name) dept1 where dept1.c1 > 'c' and (dept1.c2 > 30 or dept1.c1 < 'z')`,
		expect: ``,
	},
	{
		query:  `select deptno from emp group by deptno having count(*) > 1`,
		expect: ``,
	},
	{
		query:  `select emp.deptno, count(*) from emp where emp.sal > '12' group by emp.deptno`,
		expect: ``,
	},
	{
		query:  `select a.name from dept a left join dept b on b.deptno > 10 right join dept c on b.deptno > 10 `,
		expect: ``,
	},
	{
		query:  `select a.name from dept a left join dept b on b.deptno > 10 right join dept c on b.deptno > 10 `,
		expect: ``,
	},
	{
		query:  `select * from dept a left join (select name, 1 from dept) as b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from (select name, 1 from dept) as a right join dept b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from dept a left join (select x name, y is not null from (values (2, cast(null as integer)), (2, 1)) as t(x, y)) b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from dept a left join (select name, 1 + 1 from dept) as b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from (select name, 1 from dept) a full join (select name, 1 from dept) as b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from dept a left join (select name from dept) as b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select * from dept a left join ( select name, deptno > 10 and cast(null as boolean) from dept) as b on a.name = b.name`,
		expect: ``,
	},
	{
		query:  `select a.name from dept a union all select b.name from dept b order by name limit 10`,
		expect: ``,
	},
	{
		query:  `select a.name from dept a union all select b.name from dept b order by name`,
		expect: ``,
	},
	{
		query:  `select a.name from dept a union all select b.name from dept b order by name limit 0`,
		expect: ``,
	},
	{
		query:  `select count(*) as c from sales.emp where deptno = 10 group by deptno, sal order by deptno desc nulls last`,
		expect: ``,
	},
	{
		query:  `select count(*) as c from sales.emp where deptno = 10 group by deptno, sal order by deptno, sal desc nulls first`,
		expect: ``,
	},
	{
		query:  `select * from dept where exists ( select * from emp where emp.deptno = dept.deptno and emp.sal > 100)`,
		expect: ``,
	},
	{
		query:  `select dept.* from dept join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		expect: ``,
	},
	{
		query:  `select dept.* from dept right join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		expect: ``,
	},
	{
		query:  `select dept.* from dept full join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		expect: ``,
	},
	{
		query:  `select name from dept left join ( select distinct deptno from emp where sal > 100) using (deptno)`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from dept where dept.deptno in ( select emp.deptno from emp))R where R.deptno <=10`,
		expect: ``,
	},
	{
		query:  `select e1.sal from (select * from emp where deptno = 200) as e1 where e1.deptno in ( select e2.deptno from emp e2 where e2.sal = 100)`,
		expect: ``,
	},
	{
		query:  `select name, max(name), avg(deptno), min(name) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, stddev_pop(deptno), avg(deptno), stddev_samp(deptno),var_pop(deptno), var_samp(deptno) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select max(deptno), count(distinct ename) from sales.emp`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename), sum(sal) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select count(distinct deptno), sum(sal) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename), count(distinct job, ename), count(distinct deptno, job), sum(sal) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename), count(distinct job) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select count(distinct ename), count(distinct job) from sales.emp`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename), count(distinct job, ename), count(distinct deptno, job), sum(sal) from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct deptno, job) as cddj, sum(sal) as s from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, count(distinct ename) as cde, count(distinct job, ename) as cdje, count(distinct deptno, job) as cddj, sum(sal) as s from sales.emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, job, count(distinct ename) from sales.emp group by rollup(deptno,job)`,
		expect: ``,
	},
	{
		query:  `select deptno, job, count(distinct ename), sum(sal) from sales.emp group by rollup(deptno,job)`,
		expect: ``,
	},
	{
		query:  `select emp.empno, count(*), avg(distinct dept.deptno) from sales.emp emp inner join sales.dept dept on emp.deptno = dept.deptno group by emp.empno`,
		expect: ``,
	},
	{
		query:  `select name, sum(distinct cn), sum(distinct sm) from ( select name, count(dept.deptno) as cn,sum(dept.deptno) as sm from sales.dept group by name) group by name`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, SUM(deptno), SUM(DISTINCT sal), MAX(deptno), MAX(comm) FROM emp GROUP BY deptno`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, COUNT(deptno), SUM(DISTINCT sal) FROM emp GROUP BY deptno`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, SUM(comm), MIN(comm), SUM(DISTINCT sal) FROM emp GROUP BY deptno`,
		expect: ``,
	},
	{
		query:  `SELECT sal, SUM(comm), MIN(comm), SUM(DISTINCT sal) FROM emp GROUP BY sal`,
		expect: ``,
	},
	{
		query:  `SELECT empno, SUM(distinct sal), MIN(sal), MIN(distinct sal), MAX(distinct sal), bit_and(distinct sal), bit_or(sal), count(distinct sal) from sales.emp group by empno, deptno `,
		expect: ``,
	},
	{
		query:  `SELECT sal, SUM(comm), AVG(DISTINCT comm), SUM(DISTINCT sal) FROM emp GROUP BY sal`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, SUM(comm), MIN(comm), COUNT(DISTINCT sal, comm) FROM emp GROUP BY deptno`,
		expect: ``,
	},
	{
		query:  `SELECT deptno, SUM(comm), MIN(comm), COUNT(DISTINCT sal, deptno, comm) FROM emp GROUP BY deptno`,
		expect: ``,
	},
	{
		query:  `select empno + deptno from emp where sal = 10 * comm and upper(ename) = 'FOO'`,
		expect: ``,
	},
	{
		query:  `select count(*) from emp where case when mgr < 10 then true else false end`,
		expect: ``,
	},
	{
		query:  `select e.sal + b.comm from emp e inner join bonus b on e.ename = b.ename and e.deptno = 10`,
		expect: ``,
	},
	{
		query:  `select job, sum(sal + 100) over (partition by deptno) from (select * from emp e1 union all select * from emp e2)`,
		expect: ``,
	},
	{
		query:  `select t1.c_nationkey, t2.a as fake_col2 from SALES.CUSTOMER as t1, unnest(t1.fake_col) as t2(a)`,
		expect: ``,
	},
	{
		query:  `SELECT e1.empno FROM emp e1 where exists (select empno, deptno from dept d2 where e1.deptno = d2.deptno)`,
		expect: ``,
	},
	{
		query:  `select t1.name, t2.ename from DEPT_NESTED as t1, unnest(t1.employees) as t2`,
		expect: ``,
	},
	{
		query:  `select t1.name, t2.ename from DEPT_NESTED as t1, unnest(t1.employees) as t2`,
		expect: ``,
	},
	{
		query:  `select sum(t1.deptno + 1) over (partition by t1.name), count(t2.empno) over () from DEPT_NESTED as t1, unnest(t1.employees) as t2`,
		expect: ``,
	},
	{
		query:  `SELECT e.empno FROM emp as e WHERE exists ( SELECT * FROM ( SELECT deptno * 2 AS twiceDeptno FROM dept) AS d WHERE e.deptno = d.twiceDeptno)`,
		expect: ``,
	},
	{
		query:  `SELECT e.empno FROM emp as e WHERE exists ( SELECT * FROM ( SELECT deptno * 2 AS twiceDeptno FROM dept) AS d WHERE e.deptno = d.twiceDeptno)`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from emp e inner join bonus b on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then -1 * e.sal else e.sal end from emp e inner join bonus b on e.ename = b.ename group by case when e.sal < 11 then -1 * e.sal else e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from emp e left outer join bonus b on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from bonus b left outer join emp e on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then -1 * e.sal else e.sal end from bonus b left outer join emp e on e.ename = b.ename group by case when e.sal < 11 then -1 * e.sal else e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from emp e right outer join bonus b on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then -1 * e.sal else e.sal end from emp e right outer join bonus b on e.ename = b.ename group by case when e.sal < 11 then -1 * e.sal else e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from bonus b right outer join emp e on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then -1 * e.sal else e.sal end from bonus b right outer join emp e on e.ename = b.ename group by case when e.sal < 11 then -1 * e.sal else e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then 11 else -1 * e.sal end from emp e full outer join bonus b on e.ename = b.ename group by case when e.sal < 11 then 11 else -1 * e.sal end`,
		expect: ``,
	},
	{
		query:  `select count(*), case when e.sal < 11 then -1 * e.sal else e.sal end from emp e full outer join bonus b on e.ename = b.ename group by case when e.sal < 11 then -1 * e.sal else e.sal end`,
		expect: ``,
	},
	{
		query:  `select e.sal + b.comm, count(e.empno) over (partition by e.deptno) from emp e join bonus b on e.ename = b.ename and e.deptno = 10`,
		expect: ``,
	},
	{
		query:  `select e.sal + b.comm, count(b.sal) over (partition by b.job) from emp e join bonus b on e.ename = b.ename and e.deptno = 10`,
		expect: ``,
	},
	{
		query:  `select e.sal + b.comm, sum(b.sal + b.sal + 100) over (partition by b.job) from emp e join bonus b on e.ename = b.ename and e.deptno = 10`,
		expect: ``,
	},
	{
		query:  `select sal from (select * from emp e1 union all select * from emp e2)`,
		expect: ``,
	},
	{
		query:  `select r1.sal from (select * from emp e1 union all select * from emp e2) r1, emp r2`,
		expect: ``,
	},
	{
		query:  `select r1.sal from emp r1, (select * from emp e1 union all select * from emp e2) r2`,
		expect: ``,
	},
	{
		query:  `select d.name as dname,e.ename as ename from emp e inner join dept d on e.deptno=d.deptno where d.name='Propane'`,
		expect: ``,
	},
	{
		query:  `select name from ( select * from dept where deptno = 10) where deptno = 10 `,
		expect: ``,
	},
	{
		query:  `select * from ( select * from ( select name, deptno from dept union all select name, deptno from ( select name, deptno, count(1) from dept group by name, deptno union all select name, deptno, count(1) from dept group by name, deptno ) subq ) a union all select name, deptno from dept ) aa `,
		expect: ``,
	},
	{
		query:  `select * from ( select * from ( select name, deptno from ( select name, deptno, count(1) from dept group by name, deptno except all select name, deptno, 1 from dept ) subq except all select name, deptno from ( select name, deptno, 1 from dept except all select name, deptno, count(1) from dept group by name, deptno ) subq2 ) a except all select name, deptno from dept ) aa `,
		expect: ``,
	},
	{
		query:  `select * from ( select d.deptno, e.ename from emp as e join dept as d on e.deptno = d.deptno and d.deptno = 10) where deptno = 10 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 union all select * from emp where deptno = 20 union all select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 union distinct select * from emp where deptno = 20 select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 union select * from emp where deptno = 20 union all select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 union all select * from emp where deptno = 20 union select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 union select * from emp where deptno = 20 intersect select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 intersect select * from emp where deptno = 20 intersect select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 intersect select * from emp where deptno = 20 intersect select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 intersect select * from emp where deptno = 20 intersect all select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 except select * from emp where deptno = 20 except select * from emp where deptno = 30 `,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno = 10 except select * from ( select * from emp where deptno = 20 except select * from emp where deptno = 30)`,
		expect: ``,
	},
	{
		query:  `select upper(ename) from emp union all select lower(ename) from emp`,
		expect: ``,
	},
	{
		query:  `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and e1.empno = e2.empno`,
		expect: ``,
	},
	{
		query:  `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno`,
		expect: ``,
	},
	{
		query:  `select e.ename from emp e, dept d where e.deptno = d.deptno and e.ename = 'foo'`,
		expect: ``,
	},
	{
		query:  `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno`,
		expect: ``,
	},
	{
		query:  `select * from (select * from emp e1 left outer join dept d on e1.deptno = d.deptno where d.deptno > 3) where ename LIKE 'bar'`,
		expect: ``,
	},
	{
		query:  `select 1+2, d.deptno+(3+4), (5+6)+d.deptno, cast(null as integer), coalesce(2,null), row(7+8) from dept d inner join emp e on d.deptno = e.deptno + (5-5) where d.deptno=(7+8) and d.deptno=(8+7) and d.deptno=coalesce(2,null)`,
		expect: ``,
	},
	{
		query:  `select d.deptno from dept d where d.deptno=7 and d.deptno=8`,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno=7 and deptno=8 and empno = 10 and mgr is null and empno = 10`,
		expect: ``,
	},
	{
		query:  `select d.deptno from dept d where d.deptno<>7 or d.deptno<>8`,
		expect: ``,
	},
	{
		query:  `select e.empno from emp e where e.mgr<>7 or e.mgr<>8`,
		expect: ``,
	},
	{
		query:  `select d.deptno from dept d where not(d.deptno=7 and d.deptno=8)`,
		expect: ``,
	},
	{
		query:  `select e.empno from emp e where not(e.mgr=7 and e.mgr=8)`,
		expect: ``,
	},
	{
		query:  `select d.deptno from dept d where not(d.deptno=7 and d.name='foo' and d.deptno=8)`,
		expect: ``,
	},
	{
		query:  `select e.empno from emp e where not(e.mgr=7 and e.deptno=8 and e.mgr=8)`,
		expect: ``,
	},
	{
		query:  `select * from emp where deptno=7 and empno = 10 and mgr is null and empno = 10`,
		expect: ``,
	},
	{
		query:  `select * from EMPNULLABLES_20 where sal is null or sal is not null`,
		expect: ``,
	},
	{
		query:  `select * from EMPNULLABLES_20 where sal is not null or sal is null`,
		expect: ``,
	},
	{
		query:  `select p1 is not distinct from p0 from (values (2, cast(null as integer))) as t(p0, p1)`,
		expect: ``,
	},
	{
		query:  `select e.mgr is not distinct from f.mgr from emp e join emp f on (e.mgr=f.mgr) where e.mgr is null`,
		expect: ``,
	},
	{
		query:  `select mgr from emp where mgr=10`,
		expect: ``,
	},
	{
		query:  `select count(1) from emp where cast(null as integer) = 1`,
		expect: ``,
	},
	{
		query:  `select count(1) from emp where case deptno when 20 then 2 when 10 then 1 else 3 end = 1`,
		expect: ``,
	},
	{
		query:  `select count(1) from emp where case deptno when 20 then 2 when 10 then 1 else cast(null as integer) end = 1`,
		expect: ``,
	},
	{
		query:  `select count(1) from emp where case deptno when 30 then 1 when 20 then 2 when 10 then 1 when 30 then 111 else 0 end = 1`,
		expect: ``,
	},
	{
		query:  `select * from emp e1, emp e2 where coalesce(e1.mgr, -1) = coalesce(e2.mgr, -1)`,
		expect: ``,
	},
	{
		query:  `select * from (values (1,2)) where 1 + 2 > 3 + CAST(NULL AS INTEGER)`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from ( select cast(null as integer) as n from emp) where n is null and n is null) where n is null`,
		expect: ``,
	},
	{
		query:  `select * from (values (1,2)) where false`,
		expect: ``,
	},
	{
		query:  `select * from ( select upper(substring(x FROM 1 FOR 2) || substring(x FROM 3)) as u, substring(x FROM 1 FOR 1) as s from ( select 'table' as x from (values (true)) union select 'view' from (values (true)) union select 'foreign table' from (values (true)) ) ) where u = 'TABLE'`,
		expect: ``,
	},
	{
		query:  `select e.ename from emp e, dept d where e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select e.ename from emp e, dept d where e.deptno = d.deptno and e.ename = 'foo'`,
		expect: ``,
	},
	{
		query:  `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno`,
		expect: ``,
	},
	{
		query:  `select e1.ename from emp e1, dept d, emp e2 where e1.deptno = d.deptno and d.deptno = e2.deptno and d.name = 'foo'`,
		expect: ``,
	},
	{
		query:  `select e.* from (select ename, trim(job), sal * 2, deptno from emp) e, dept d where e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select a, b from (values (10, 'x'), (20, 'y')) as t(a, b) where a < 15`,
		expect: ``,
	},
	{
		query:  `select a + b from (values (10, 1), (20, 3)) as t(a, b)`,
		expect: ``,
	},
	{
		query:  `select a + b as x, b, a from (values (10, 1), (30, 7), (20, 3)) as t(a, b) where a - b < 21`,
		expect: ``,
	},
	{
		query:  `select case when false then cast(2.1 as float) else cast(1 as integer) end as newcol from emp`,
		expect: ``,
	},
	{
		query:  `select empno + case when 'a' = 'a' then 1 else null end as newcol from emp`,
		expect: ``,
	},
	{
		query:  `select empno from emp where empno=10 and empno is null`,
		expect: ``,
	},
	{
		query:  `select empno from emp where empno=10 and empno is not null`,
		expect: ``,
	},
	{
		query:  `select empno from emp where empno=10 and not(empno=10)`,
		expect: ``,
	},
	{
		query:  `select empno from emp where empno>10 and empno<=10`,
		expect: ``,
	},
	{
		query:  `select sal, t from (select sal, current_timestamp t from emp) where t > TIMESTAMP '2018-01-01 00:00:00'`,
		expect: ``,
	},
	{
		query:  `select empno from emp where case when sal > 1000 then empno else sal end = 1`,
		expect: ``,
	},
	{
		query:  `insert into EMPNULLABLES(EMPNO, ENAME, JOB) (select 0, 'null', NULL)`,
		expect: ``,
	},
	{
		query:  `select a + b as x, b, a from (values (10, 1), (30, 7)) as t(a, b) where a - b < 0`,
		expect: ``,
	},
	{
		query:  `select col1, col2, col3 from ( select empno, sum(100) over (partition by deptno, sal order by sal) as col1, sum(100) over (partition by sal order by deptno) as col2, sum(sal) over (partition by deptno order by sal) as col3 from emp where sal = 5000)`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from (values (10, 1), (30, 3)) as t (x, y) union all select * from (values (20, 2)) ) where x + y > 30`,
		expect: ``,
	},
	{
		query:  `select z + x from ( select x + y as z, x from ( select * from (values (10, 1), (30, 3)) as t (x, y) where x + y > 50))`,
		expect: ``,
	},
	{
		query:  `select z + x from ( select x + y as z, x from ( select * from (values (10, 1), (30, 3)) as t (x, y) where x + y > 50))`,
		expect: ``,
	},
	{
		query:  `select * from (values (30, 3))intersect select * from (values (10, 1), (30, 3)) as t (x, y) where x > 50 intersect select * from (values (30, 3))`,
		expect: ``,
	},
	{
		query:  `select * from (values (30, 3)) as t (x, y) where x > 30 except select * from (values (20, 2)) except select * from (values (40, 4))`,
		expect: ``,
	},
	{
		query:  `select * from (values (30, 3)) as t (x, y) except select * from (values (20, 2)) as t (x, y) where x > 30 except select * from (values (40, 4)) except select * from (values (50, 5)) as t (x, y) where x > 50`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from emp where false) as e join dept as d on e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from emp where false) e left join dept d on e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select * from ( select * from emp where false) e right join dept d on e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select * from emp where false order by deptno`,
		expect: ``,
	},
	{
		query:  `select * from emp order by deptno limit 0`,
		expect: ``,
	},
	{
		query:  `select sum(empno) from emp where false group by deptno`,
		expect: ``,
	},
	{
		query:  `select sum(empno) from emp where false`,
		expect: ``,
	},
	{
		query:  `select count(*), sum(empno) from emp where false`,
		expect: ``,
	},
	{
		query:  `select cast(d.name as varchar(128)), cast(e.empno as integer) from dept as d inner join emp as e on cast(d.deptno as integer) = cast(e.deptno as integer) where cast(e.job as varchar(1)) = 'Manager'`,
		expect: ``,
	},
	{
		query:  `select * from emp where cast((empno + (10/2)) as int) = 13`,
		expect: ``,
	},
	{
		query:  `select case when empno = 1 then 1 when 1 IS NOT NULL then 2 else null end as qx from emp`,
		expect: ``,
	},
	{
		query:  `insert into sales.dept(deptno, name) select empno, cast(job as varchar(128)) from sales.empnullables`,
		expect: ``,
	},
	{
		query:  `select ename, sal, deptno from ( select ename, sal, deptno from emp where sal > 5000)group by ename, sal, deptno`,
		expect: ``,
	},
	{
		query:  `select ename, sal, deptno from ( select ename, sal, deptno from emp where sal > 5000)group by rollup(ename, sal, deptno)`,
		expect: ``,
	},
	{
		query:  `select 2, deptno, job from emp as e1 union all select 2, deptno, job from emp as e2`,
		expect: ``,
	},
	{
		query:  `select 2, deptno, job from emp as e1 union all select 1, deptno, job from emp as e2`,
		expect: ``,
	},
	{
		query:  `select 2, 3 from emp as e1 union all select 2, 3 from emp as e2`,
		expect: ``,
	},
	{
		query:  `select x, sum(z), y from ( select deptno as x, empno as y, sal as z, sal * 2 as zz from emp) group by x, y`,
		expect: ``,
	},
	{
		query:  `select x, sum(z), y from ( select deptno as x, empno as y, sal as z, sal * 2 as zz from emp) group by rollup(x, y)`,
		expect: ``,
	},
	{
		query:  `select sum(sal) from emp`,
		expect: ``,
	},
	{
		query:  `select empno, deptno, sum(sal) from emp group by grouping sets ((empno, deptno),(deptno),(empno))`,
		expect: ``,
	},
	{
		query:  `select empno, deptno, sum(empno) from emp group by grouping sets ((empno, deptno),(deptno),(empno))`,
		expect: ``,
	},
	{
		query:  `select sum(sal) filter (where empno = 40) from emp`,
		expect: ``,
	},
	{
		query:  `select sum(sal) as sum_sal, count(distinct case when job = 'CLERK' then deptno else null end) as count_distinct_clerk, sum(case when deptno = 10 then sal end) as sum_sal_d10, sum(case when deptno = 20 then sal else 0 end) as sum_sal_d20, sum(case when deptno = 30 then 1 else 0 end) as count_d30, count(case when deptno = 40 then 'x' end) as count_d40, count(case when deptno = 20 then 1 end) as count_d20 from emp`,
		expect: ``,
	},
	{
		query:  `select deptno, job from (select deptno, job from emp as e1 group by deptno,job union all select deptno, job from emp as e2 group by deptno,job) group by deptno,job`,
		expect: ``,
	},
	{
		query:  `select deptno, job from (select deptno, job from emp as e1 group by deptno,job union all select deptno, job from emp as e2 group by deptno,job) group by deptno,job`,
		expect: ``,
	},
	{
		query:  `select job, deptno from (select job, deptno from emp as e1 group by job, deptno union all select job, deptno from emp as e2 group by job, deptno) group by job, deptno`,
		expect: ``,
	},
	{
		query:  `select job, c from (select job, deptno c from emp as e1 group by job, deptno union all select job, deptno from emp as e2 group by job, deptno) group by job, c`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno where e.deptno > 7`,
		expect: ``,
	},
	{
		query:  `select 1 from (select * from sales.emp where deptno > 7) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from (select deptno, count(*) from sales.emp where deptno > 7 group by deptno) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from (select deptno from sales.emp where deptno > 7 union all select deptno from sales.emp where deptno > 10) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno inner join sales.emp f on e.deptno = f.deptno where d.deptno > 7`,
		expect: ``,
	},
	{
		query:  `select 1 from (select deptno, count(*) from sales.emp where deptno > 7 group by deptno) d inner join sales.emp e on d.deptno = e.deptno inner join sales.emp f on e.deptno = f.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d left outer join sales.emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d right outer join sales.emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d full outer join sales.emp e on d.deptno = e.deptno where d.deptno > 7 and e.deptno > 9`,
		expect: ``,
	},
	{
		query:  `select 1 from (select comm as deptno from sales.emp where deptno > 7) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from (select comm as deptno from sales.emp where comm > 7) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno where d.deptno in (7, 9) or d.deptno > 10`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno where d.deptno in (7, 9) or d.comm > 10`,
		expect: ``,
	},
	{
		query:  `select 1 from (select deptno from sales.emp where deptno > 7 union all select deptno from sales.emp where deptno > 10 union all select deptno from sales.emp where deptno > 1) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from (select empno, deptno from sales.emp where deptno > 7 or empno < 10 union all select empno, deptno from sales.emp where deptno > 10 or empno < deptno union all select empno, deptno from sales.emp where deptno > 1) d inner join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select d.deptno, e.deptno from (select deptno from sales.emp where deptno < 4) d inner join (select deptno from sales.emp where deptno > 7 union all select deptno from sales.emp) e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno where 1 = 1`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.emp d inner join sales.emp e on d.deptno = e.deptno where d.deptno > 7 and e.sal = e.deptno and d.comm = d.deptno and d.comm + d.deptno > d.comm/2`,
		expect: ``,
	},
	{
		query:  `select deptno, deptno + 1, empno + deptno from sales.emp where deptno = 10`,
		expect: ``,
	},
	{
		query:  `select * from (select * from sales.emp where deptno = 10) where deptno + 5 > empno`,
		expect: ``,
	},
	{
		query:  `select * from (select * from sales.emp where deptno > 10) where empno > 3 and deptno > 5`,
		expect: ``,
	},
	{
		query:  `select * from (select * from sales.emp where empno = 10) as e left join sales.dept as d on e.empno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select * from (select * from sales.emp where empno = 10) as e join sales.dept as d on e.empno = d.deptno and e.deptno + e.empno = d.deptno + 5`,
		expect: ``,
	},
	{
		query:  `SELECT e1.empno FROM emp e1, dept d1 where e1.deptno = d1.deptno and e1.deptno < 10 and d1.deptno < 15 and e1.sal > (select avg(sal) from emp e2 where e1.empno = e2.empno)`,
		expect: ``,
	},
	{
		query:  `SELECT e1.empno FROM emp e1, dept d1 where e1.deptno = d1.deptno and e1.deptno < 10 and d1.deptno < 15 and e1.sal > (select avg(sal) from emp e2 where e1.empno = e2.empno)`,
		expect: ``,
	},
	{
		query:  `select count(empno) over(), deptno from emp`,
		expect: ``,
	},
	{
		query:  `select col1, col2 from ( select empno, sum(100) over (partition by deptno order by sal) as col1, sum(1000) over(partition by deptno order by sal) as col2 from emp)`,
		expect: ``,
	},
	{
		query:  `select job, empno, sal, sum(sal) as s from emp where empno = 10 group by job, empno, sal`,
		expect: ``,
	},
	{
		query:  `select ename, sal from (select '1', ename, sal from emp where ename = 'John') subq group by ename, sal`,
		expect: ``,
	},
	{
		query:  `select e1.ename, r from ( select ename, rank() over(partition by deptno order by sal) as r from emp) e1 where r < 2`,
		expect: ``,
	},
	{
		query:  `select e1.ename, r from ( select ename, rank() over(partition by deptno order by sal) + 1 as r from emp) e1 where r < 2`,
		expect: ``,
	},
	{
		query:  `select sum(deptno) over(partition by deptno order by sal) as sum1, sum(deptno + sal) over(partition by deptno order by sal) as sum2 from emp`,
		expect: ``,
	},
	{
		query:  `select count(*) over (w), count(*) over w from emp window w as (partition by empno order by empno)`,
		expect: ``,
	},
	{
		query:  `select empno, deptno, w_count from ( select empno, deptno, count(empno) over (w) w_count from emp window w as (partition by deptno order by empno) ) sub_query where w_count is null`,
		expect: ``,
	},
	{
		query:  `select empno, deptno, w_count from ( select empno, deptno, count(empno) over (ROWS BETWEEN 10 PRECEDING AND 1 PRECEDING) w_count from emp ) sub_query where w_count is null`,
		expect: ``,
	},
	{
		query:  `SELECT avg(sum(sal) + 2 * min(empno) + 3 * avg(empno)) over (partition by deptno) from emp group by deptno`,
		expect: ``,
	},
	{
		query:  `SELECT min(empno), sum(sal), sum(sum(sal)) over (partition by min(empno) order by sum(sal)) from emp group by deptno`,
		expect: ``,
	},
	{
		query:  `select e.job,d.name from (select * from sales.emp where ename = 'A') as e join sales.dept as d on e.job = d.name group by e.job,d.name`,
		expect: ``,
	},
	{
		query:  `select e.ename from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name group by e.ename`,
		expect: ``,
	},
	{
		query:  `select d.ename from (select * from sales.emp where ename = 'A') as e left outer join sales.emp as d on e.job = d.job group by d.ename`,
		expect: ``,
	},
	{
		query:  `select e.ename, d.mgr from (select * from sales.emp where ename = 'A') as e left outer join sales.emp as d on e.job = d.job group by e.ename,d.mgr`,
		expect: ``,
	},
	{
		query:  `select e.job from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name group by e.job`,
		expect: ``,
	},
	{
		query:  `select d.name from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name group by d.name`,
		expect: ``,
	},
	{
		query:  `select e.job,d.name from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name group by e.job,d.name`,
		expect: ``,
	},
	{
		query:  `select e.job from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job`,
		expect: ``,
	},
	{
		query:  `select d.name from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by d.name`,
		expect: ``,
	},
	{
		query:  `select e.job, d.name from (select * from sales.emp where ename = 'A') as e left outer join sales.dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job, d.name`,
		expect: ``,
	},
	{
		query:  `select count(e.ename) from (select * from sales.emp where empno = 10) as e left outer join sales.emp as d on e.job = d.job group by e.ename,d.mgr`,
		expect: ``,
	},
	{
		query:  `select e.empno,d.deptno from (select * from sales.emp where empno = 10) as e left outer join sales.dept as d on e.empno < d.deptno group by e.empno,d.deptno`,
		expect: ``,
	},
	{
		query:  `select e.job from (select * from sales.emp where ename = 'A') as e right outer join sales.dept as d on e.job = d.name group by e.job`,
		expect: ``,
	},
	{
		query:  `select e.job from (select * from sales.emp where ename = 'A') as e full outer join sales.dept as d on e.job = d.name group by e.job`,
		expect: ``,
	},
	{
		query:  `select e.mgr, d.mgr from sales.emp as e full outer join sales.emp as d on e.mgr = d.mgr group by d.mgr, e.mgr`,
		expect: ``,
	},
	{
		query:  `select e.ename, d.mgr from (select * from sales.emp where ename = 'A') as e full outer join sales.emp as d on e.job = d.job group by e.ename,d.mgr`,
		expect: ``,
	},
	{
		query:  `select e.job from (select * from sales.emp where ename = 'A') as e full outer join sales.dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job`,
		expect: ``,
	},
	{
		query:  `select e.job,d.name from (select * from sales.emp where ename = 'A') as e join sales.dept as d on e.job = d.name and e.deptno + e.empno = d.deptno + 5 group by e.job,d.name`,
		expect: ``,
	},
	{
		query:  `select e.empno,d.deptno from (select * from sales.emp where empno = 10) as e join sales.dept as d on e.empno < d.deptno group by e.empno,d.deptno`,
		expect: ``,
	},
	{
		query:  `select e.deptno from sales.emp as e join sales.dept as d on e.deptno = d.deptno group by e.deptno`,
		expect: ``,
	},
	{
		query:  `select e.deptno, d.deptno from sales.emp as e join sales.dept as d on e.deptno = d.deptno group by e.deptno, d.deptno`,
		expect: ``,
	},
	{
		query:  `select d.deptno from sales.emp d where d.deptno IN (select e.deptno from sales.emp e where e.deptno = d.deptno or e.deptno = 4)`,
		expect: ``,
	},
	{
		query:  `select n1.SAL from EMPNULLABLES_20 n1 where n1.SAL IN ( select n2.SAL from EMPNULLABLES_20 n2 where n1.SAL = n2.SAL or n1.SAL = 4)`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp d join sales.emp e on e.deptno = d.deptno and d.deptno not in (4, 6)`,
		expect: ``,
	},
	{
		query:  `select sum(B.sal) from sales.emp as A join (select distinct sal from sales.emp) as B on A.sal=B.sal `,
		expect: ``,
	},
	{
		query:  `select A.job, B.mgr, A.deptno, max(B.hiredate1) as hiredate1, sum(B.comm1) as comm1 from sales.emp as A join (select mgr, sal, max(hiredate) as hiredate1, sum(comm) as comm1 from sales.emp group by mgr, sal) as B on A.sal=B.sal group by A.job, B.mgr, A.deptno`,
		expect: ``,
	},
	{
		query:  `select e.job,sum(sal) from (select * from sales.emp where ename = 'A') as e join sales.dept as d on e.job = d.name group by e.job,d.name`,
		expect: ``,
	},
	{
		query:  `select sum(sal) from (select * from sales.emp where ename = 'A') as e join sales.dept as d on e.job = d.name`,
		expect: ``,
	},
	{
		query:  `select sum(sal) from (select * from sales.emp where ename = 'A') as e join sales.dept as d on e.job = d.name`,
		expect: ``,
	},
	{
		query:  `select e.job, min(sal) as min_sal, min(e.deptno) as min_deptno, sum(sal) + 1 as sum_sal_plus, max(sal) as max_sal, sum(sal) as sum_sal_2, count(sal) as count_sal, count(mgr) as count_mgr from sales.emp as e join sales.dept as d on e.job = d.name group by e.job,d.name`,
		expect: ``,
	},
	{
		query:  `select d.name, sum(sal) as sum_sal, count(*) as c from sales.emp as e join (select distinct name from sales.dept) as d on e.job = d.name group by d.name`,
		expect: ``,
	},
	{
		query:  `select count(*) from sales.emp join sales.dept on job = name`,
		expect: ``,
	},
	{
		query:  `select count(*) volume, sum(C1.sal) C1_sum_sal from (select sal, ename from sales.emp where 1=2) C1 inner join (select ename from sales.emp) C2 on C1.ename = C2.ename `,
		expect: ``,
	},
	{
		query:  `select count(distinct sal) from sales.emp join sales.dept on job = name`,
		expect: ``,
	},
	{
		query:  `select deptno c, min(y), max(z) z, sum(r), sum(m) n, sum(x) sal from ( select deptno, ename, sum(sal) x, max(sal) z, min(sal) y, count(hiredate) m, count(mgr) r from sales.emp group by deptno, ename) t group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, empno, sum(x), sum(y) from ( select ename, empno, deptno, sum(sal) x, count(mgr) y from sales.emp group by deptno, ename, empno) t group by grouping sets(deptno, empno)`,
		expect: ``,
	},
	{
		query:  `select deptno, sum(x) from ( select ename, deptno, sum(sal) x from sales.emp group by cube(deptno, ename)) t group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, sum(x) from ( select ename, deptno, count(distinct sal) x from sales.emp group by deptno, ename) t group by deptno`,
		expect: ``,
	},
	{
		query:  `select deptno, avg(x) from ( select mgr, deptno, avg(sal) x from sales.emp group by deptno, mgr) t group by deptno`,
		expect: ``,
	},
	{
		query:  `select sum(x) from ( select mgr, deptno, count(sal) x from sales.emp group by deptno, mgr) t`,
		expect: ``,
	},
	{
		query:  `select mgr, deptno, sum(x) from ( select mgr, deptno, count(sal) x from sales.emp group by deptno, mgr) t group by cube(mgr, deptno)`,
		expect: ``,
	},
	{
		query:  `select sum(x) x, min(y) z from ( select sum(sal) x, min(sal) y from sales.emp)`,
		expect: ``,
	},
	{
		query:  `select empno, sum(sal), min(sal), max(sal), bit_and(distinct sal), bit_or(sal), count(distinct sal) from sales.emp group by empno, deptno `,
		expect: ``,
	},
	{
		query:  `select distinct empno, deptno from sales.emp `,
		expect: ``,
	},
	{
		query:  `select empno, count(mgr) from sales.emp group by empno, deptno `,
		expect: ``,
	},
	{
		query:  `select empno, max(sal), avg(sal) from sales.emp group by empno, deptno `,
		expect: ``,
	},
	{
		query:  `select empno, deptno, sum(sal) from sales.emp group by cube(empno, deptno) `,
		expect: ``,
	},
	{
		query:  `select deptno, max(sal) from sales.emp group by deptno `,
		expect: ``,
	},
	{
		query:  `select mgr, sum(sum_sal) from (select mgr, deptno, sum(sal) sum_sal from sales.emp group by mgr, deptno) where deptno=100 group by mgr`,
		expect: ``,
	},
	{
		query:  `select distinct e.deptno from sales.emp e left outer join sales.dept d on e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select e.deptno, count(distinct e.job) from sales.emp e left outer join sales.dept d on e.deptno = d.deptno group by e.deptno`,
		expect: ``,
	},
	{
		query:  `select e.deptno, count(distinct d.name) from sales.emp e left outer join sales.dept d on e.deptno = d.deptno group by e.deptno`,
		expect: ``,
	},
	{
		query:  `select distinct d.deptno from sales.emp e right outer join sales.dept d on e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select d.deptno, count(distinct d.name) from sales.emp e right outer join sales.dept d on e.deptno = d.deptno group by d.deptno`,
		expect: ``,
	},
	{
		query:  `select d.deptno, count(distinct e.job) from sales.emp e right outer join sales.dept d on e.deptno = d.deptno group by d.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT distinct e.deptno FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, COUNT(DISTINCT d2.name) FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno GROUP BY e.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT distinct e.deptno, d2.name FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, COUNT(DISTINCT d1.name, d2.name) FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno GROUP BY e.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, d2.deptno FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, d1.deptno FROM sales.emp e LEFT JOIN sales.dept d1 ON e.deptno = d1.deptno LEFT JOIN sales.dept d2 ON e.deptno = d2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e1.deptno, d.deptno FROM sales.emp e1 LEFT JOIN sales.emp e2 ON e1.deptno = e2.deptno LEFT JOIN sales.dept d ON e1.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno FROM sales.emp e LEFT JOIN sales.dept d ON e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e1.deptno FROM sales.emp e1 LEFT JOIN sales.emp e2 ON e1.deptno = e2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, d.name FROM sales.emp e LEFT JOIN sales.dept d ON e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno FROM sales.dept d RIGHT JOIN sales.emp e ON e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e2.deptno FROM sales.emp e1 RIGHT JOIN sales.emp e2 ON e1.deptno = e2.deptno`,
		expect: ``,
	},
	{
		query:  `SELECT e.deptno, d.name FROM sales.dept d RIGHT JOIN sales.emp e ON e.deptno = d.deptno`,
		expect: ``,
	},
	{
		query:  `select 1 from sales.dept d left outer join sales.emp e on d.deptno = e.deptno`,
		expect: ``,
	},
	{
		query:  `select d.deptno, e.deptno from sales.dept d, sales.emp e where d.deptno + 10 = e.deptno * 2`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e left join ( select * from sales.dept d) d on e.deptno = d.deptno order by sal limit 10`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e right join ( select * from sales.dept d) d on e.deptno = d.deptno order by name`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e left join ( select * from sales.dept) d on e.deptno = d.deptno order by sal, name limit 10`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e right join ( select * from sales.dept d) d on e.deptno = d.deptno order by name`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e right join ( select * from sales.dept d) d on e.deptno = d.deptno limit 10`,
		expect: ``,
	},
	{
		query:  `select d.deptno, empno from sales.dept d right join sales.emp e using (deptno) limit 10 offset 2`,
		expect: ``,
	},
	{
		query:  `select d.deptno, empno from sales.dept d left join sales.emp e using (deptno) order by d.deptno offset 1`,
		expect: ``,
	},
	{
		query:  `select d.deptno from sales.dept d order by cast(d.deptno as integer) offset 1`,
		expect: ``,
	},
	{
		query:  `select d.deptno from sales.dept d order by cast(d.deptno as double) offset 1`,
		expect: ``,
	},
	{
		query:  `select d.deptno from sales.dept d order by cast(d.deptno as varchar(10)) offset 1`,
		expect: ``,
	},
	{
		query:  `select count(*) as c from sales.emp where deptno = 10 group by deptno, sal`,
		expect: ``,
	},
	{
		query:  `select count(*) as c from sales.emp where deptno = 10 group by deptno`,
		expect: ``,
	},
	{
		query:  `select job from sales.emp where sal is null and job = 'Clerk' group by sal, job having count(*) > 3`,
		expect: ``,
	},
	{
		query:  `select hiredate from sales.emp where sal is null and hiredate = current_timestamp group by sal, hiredate having count(*) > 3`,
		expect: ``,
	},
	{
		query:  `select * from (values (false),(true)) as q (col1) where not(col1)`,
		expect: ``,
	},
	{
		query:  `select empno, (select deptno from sales.emp where empno < 20) as d from sales.emp`,
		expect: ``,
	},
	{
		query:  `select sal, empno NOT IN ( select deptno from dept where emp.job=dept.name) from emp`,
		expect: ``,
	},
	{
		query:  `select sal from emp where empno NOT IN ( select deptno from dept where emp.job = dept.name)`,
		expect: ``,
	},
	{
		query:  `select * from emp e1 where e1.empno NOT IN (select empno from (select ename, empno, sal as r from emp) e2 where r > 2 and e1.ename= e2.ename)`,
		expect: ``,
	},
	{
		query:  `select * from emp e1 where e1.empno > ALL (select deptno from dept)`,
		expect: ``,
	},
	{
		query:  `select * from emp e1 where e1.empno > SOME (select deptno from dept)`,
		expect: ``,
	},
	{
		query:  `select name, deptno > ANY ( select deptno from emp) from dept`,
		expect: ``,
	},
	{
		query:  `select deptno, name = ANY ( select mgr from emp) from dept`,
		expect: ``,
	},
	{
		query:  `select empno > ANY ( select deptno from dept where emp.job = dept.name) from emp `,
		expect: ``,
	},
	{
		query:  `select * from emp where empno > ANY ( select deptno from dept where emp.job = dept.name) `,
		expect: ``,
	},
	{
		query:  `select * from emp e1 where e1.deptno = SOME (select deptno from dept)`,
		expect: ``,
	},
	{
		query:  `select * from emp e1 where e1.ename= SOME (select name from dept)`,
		expect: ``,
	},
	{
		query:  `select * from emp where sal = 4 or empno NOT IN (select deptno from dept)`,
		expect: ``,
	},
	{
		query:  `select empno, deptno in (select deptno from sales.emp where empno < 20) as d from sales.emp`,
		expect: ``,
	},
	{
		query:  `with e2 as ( select empno, case when true then deptno else null end as deptno from sales.emp) select empno, deptno in (select deptno from e2 where empno < 20) as d from e2`,
		expect: ``,
	},
	{
		query:  `select empno, (empno, deptno) in ( select empno, deptno from sales.emp where empno < 20) as d from sales.emp`,
		expect: ``,
	},
	{
		query:  `select empno, exists (select deptno from sales.emp where empno < 20) as d from sales.emp`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where (select deptno from sales.emp where empno < 20) < (select deptno from sales.emp where empno > 100) or emp.sal < 100`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where deptno in (select deptno from sales.emp where empno < 20) or emp.sal < 100`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where (empno, deptno) in ( select empno, deptno from sales.emp where empno < 20) or emp.sal < 100`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where empno < case deptno in (select case when true then deptno else null end from sales.emp where empno < 20) when true then 10 when false then 20 else 30 end`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where exists (select deptno from sales.emp where empno < 20) or emp.sal < 100`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where exists (select deptno from sales.emp where empno < 20)`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp where exists (select deptno from sales.emp where empno < 20) and emp.sal < 100`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp left join sales.dept on (select deptno from sales.emp where empno < 20) < (select deptno from sales.emp where empno > 100)`,
		expect: ``,
	},
	{
		query:  `select n.n_regionkey from (select * from (select * from sales.customer) t) n where n.n_nationkey >1`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp left join sales.dept on emp.deptno in (select deptno from sales.emp where empno < 20)`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp left join sales.dept on (emp.empno, dept.deptno) in ( select empno, deptno from sales.emp where empno < 20)`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp left join sales.dept on exists (select deptno from sales.emp where empno < 20)`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp where EXISTS ( select * from emp e where emp.deptno = e.deptno)`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp where EXISTS ( select * from emp e where emp.deptno = e.deptno) AND NOT EXISTS ( select * from emp ee where ee.job = emp.job AND ee.sal=34)`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp WHERE job in ( select job from emp ee where ee.sal=34)AND EXISTS ( select * from emp e where emp.deptno = e.deptno) `,
		expect: ``,
	},
	{
		query:  `select sal from sales.emp where empno IN ( select deptno from dept where emp.job = dept.name) AND empno IN ( select empno from emp e where emp.ename = e.ename)`,
		expect: ``,
	},
	{
		query:  `select deptno, (select min(1) from emp where empno > d.deptno) as i0, (select min(0) from emp where deptno = d.deptno and ename = 'SMITH') as i1 from dept as d`,
		expect: ``,
	},
	{
		query:  `select empno from emp as e join dept as d using (deptno) where e.sal in ( select e2.sal from emp as e2 where e2.deptno > e.deptno)`,
		expect: ``,
	},
	{
		query:  `select sal from emp where empno IN ( select deptno from dept where emp.job = dept.name)`,
		expect: ``,
	},
	{
		query:  `select ename from ( select ename, deptno, sal + 1 as salPlus from emp) as e where deptno in ( select deptno from emp where sal + 1 = e.salPlus)`,
		expect: ``,
	},
	{
		query:  `select name from ( select name, deptno, deptno - 10 as deptnoMinus from dept) as d where deptno in ( select deptno from emp where sal + 1 = d.deptnoMinus)`,
		expect: ``,
	},
	{
		query:  `select empno from sales.emp as e where sal = ( select max(sal) from sales.emp e2 where e2.empno = e.empno)`,
		expect: ``,
	},
	{
		query:  `select * from struct.t t1 where c0 in ( select f1.c0 from struct.t t2)`,
		expect: ``,
	},
	{
		query:  `select * from struct.t t1 where c0 = ( select max(f1.c0) from struct.t t2 where t1.k0 = t2.k0)`,
		expect: ``,
	},
	{
		query:  `select * from struct.t t1 where c0 in ( select f1.c0 from struct.t t2 where t1.c2 = t2.c2)`,
		expect: ``,
	},
	{
		query:  `SELECT * FROM emp A where sal in (SELECT max(sal) FROM emp B where A.mgr = B.empno group by deptno, 'abc')`,
		expect: ``,
	},
	{
		query:  `SELECT * FROM (SELECT MYAGG(sal, 1) AS c FROM emp) as m, LATERAL TABLE(ramp(m.c)) AS T(s)`,
		expect: ``,
	},
	{
		query:  `SELECT * FROM (SELECT MYAGG(sal, 1) AS c FROM emp group by empno, 'abc') as m, LATERAL TABLE(ramp(m.c)) AS T(s)`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp_b as e where extract(year from birthdate) = 2014`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp_b as e where extract(year from birthdate) = 2014and extract(month from birthdate) = 4`,
		expect: ``,
	},
	{
		query:  `select * from emp where MGR > 0 and case when MGR > 0 then deptno / MGR else null end > 1`,
		expect: ``,
	},
	{
		query:  `select * from emp where ( (empno=1 and mgr=1) or (empno=null and mgr=1) ) is null`,
		expect: ``,
	},
	{
		query:  `select name, max(name), avg(deptno), min(name) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, max(name), avg(deptno), min(name) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, sum(deptno) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, stddev_pop(deptno), avg(deptno), var_pop(deptno) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, stddev_pop(deptno), avg(deptno), var_pop(deptno) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select name, stddev_pop(deptno), avg(deptno), stddev_samp(deptno), var_pop(deptno), var_samp(deptno) from sales.dept group by name`,
		expect: ``,
	},
	{
		query:  `select e.sal + b.comm from emp e inner join bonus b on (e.ename || e.job) IS NOT DISTINCT FROM (b.ename || b.job) and e.deptno = 10`,
		expect: ``,
	},
	{
		query:  `(select n_nationkey from SALES.CUSTOMER) union all (select n_name from CUSTOMER_MODIFIABLEVIEW)`,
		expect: ``,
	},
	{
		query:  `SELECT * FROM emp t1 INNER JOIN emp t2 ON t1.deptno = t2.deptno WHERE t1.ename is not distinct from t2.ename`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp join sales.dept on sales.emp.deptno = sales.dept.deptno order by sal`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e join ( select * from sales.dept d) d on e.deptno = d.deptno order by sal limit 10`,
		expect: ``,
	},
	{
		query:  `select * from sales.emp e join sales.dept d on e.deptno = d.deptno order by e.sal,d.name`,
		expect: ``,
	},
	{
		query:  `select * from sales.dept d where d.deptno in (select e.deptno from sales.emp e) order by d.deptno`,
		expect: ``,
	},
	{
		query:  `select * from sales.dept d where d.deptno in (select e.deptno from sales.emp e) order by d.deptno limit 10 offset 2`,
		expect: ``,
	},
	{
		query:  `select * from sales.dept d where d.deptno in (select e.deptno from sales.emp e) order by d.deptno offset 2`,
		expect: ``,
	},
	{
		query:  `SELECT e1.empno FROM emp e1, dept d1 where e1.deptno = d1.deptno and e1.deptno < 10 and d1.deptno < 15 and e1.sal > (select avg(sal) from emp e2 where e1.empno = e2.empno) order by e1.empno`,
		expect: ``,
	},
	{
		query:  `select ename from emp where sal > cast (100.0 as decimal(4, 1))`,
		expect: ``,
	},
	{
		query:  `select FNAME, LNAME from SALES.CUSTOMER where CONTACTNO > 10`,
		expect: ``,
	},
	{
		query:  `select sum(distinct deptno), count(distinct deptno), max(deptno) from emp`,
		expect: ``,
	},
	{
		query:  `select sum(distinct deptno), count(distinct deptno), min(deptno) from emp`,
		expect: ``,
	},
	{
		query:  `select sum(distinct deptno), count(distinct deptno), bit_and(deptno) from emp`,
		expect: ``,
	},
	{
		query:  `select sum(distinct deptno), count(distinct deptno), bit_or(deptno) from emp`,
		expect: ``,
	},
	{
		query:  `select t1.c_nationkey[0], t2.c_nationkey[0] from sales.customer as t1 left outer join sales.customer as t2 on t1.c_nationkey[0] = t2.c_nationkey[0]`,
		expect: ``,
	},
	{
		query:  `select * from sales.customer as t1 where t1.c_nationkey[0] is not null`,
		expect: ``,
	},
	{
		query:  `select * from sales.customer as t1 where t1.c_nationkey[0] is null`,
		expect: ``,
	},
}
