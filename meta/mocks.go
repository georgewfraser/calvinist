package meta

import (
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/tuple"
)

func AdventureWorks(store store.Interface) Catalog {
	cat := New(store)

	accountNumber := mkColumn("account_number", tuple.INT64)
	customerID := mkColumn("customer_id", tuple.INT64)
	firstName := mkColumn("first_name", tuple.STRING)
	lastName := mkColumn("last_name", tuple.STRING)
	modifiedDate := mkColumn("modified_date", tuple.TIMESTAMP)
	name := mkColumn("name", tuple.STRING)
	personID := mkColumn("person_id", tuple.INT64)
	storeID := mkColumn("store_id", tuple.INT64)

	mkTable(cat, "customer", customerID, personID, storeID, accountNumber, modifiedDate)
	mkTable(cat, "person", personID, firstName, lastName, modifiedDate)
	mkTable(cat, "store", storeID, name, modifiedDate)

	var table int64
	table = cat.Table(RootDatabase, "customer")
	column := func(name string) int {
		names, _, _, _, _ := cat.Schema(table)
		for i, candidate := range names {
			if candidate.Name == name {
				return i
			}
		}
		panic(name)
	}
	cat.CreateIndex(RootDatabase, "customer_pk", table, []int{column("person_id")})
	cat.CreateIndex(RootDatabase, "customer_fk_store", table, []int{column("store_id")})
	cat.PutTableCardinality(table, 1000000)
	cat.PutColumnUniqueCardinality(table, column("customer_id"), 1000000)
	cat.PutColumnUniqueCardinality(table, column("person_id"), 100000)
	cat.PutColumnUniqueCardinality(table, column("store_id"), 1000)
	cat.PutColumnUniqueCardinality(table, column("account_number"), 1000000)
	cat.PutColumnUniqueCardinality(table, column("modified_date"), 1000000)
	table = cat.Table(RootDatabase, "person")
	cat.PutTableCardinality(table, 100000)
	cat.PutColumnUniqueCardinality(table, column("person_id"), 100000)
	cat.PutColumnUniqueCardinality(table, column("first_name"), 10000)
	cat.PutColumnUniqueCardinality(table, column("last_name"), 10000)
	cat.PutColumnUniqueCardinality(table, column("modified_date"), 100000)
	table = cat.Table(RootDatabase, "store")
	cat.PutTableCardinality(table, 1000)
	cat.PutColumnUniqueCardinality(table, column("store_id"), 1000)
	cat.PutColumnUniqueCardinality(table, column("name"), 1000)
	cat.PutColumnUniqueCardinality(table, column("modified_date"), 1000)

	return cat
}

func Calcite(store store.Interface) Catalog {
	cat := New(store)

	// Register "EMP" table.
	mkTable(cat, "emp",
		mkColumn("empno", tuple.INT64),
		mkColumn("ename", tuple.STRING),
		mkColumn("job", tuple.STRING),
		mkColumn("mgr", tuple.INT64),
		mkColumn("hiredate", tuple.TIMESTAMP),
		mkColumn("sal", tuple.INT64),
		mkColumn("comm", tuple.INT64),
		mkColumn("deptno", tuple.INT64),
		mkColumn("slacker", tuple.BOOL),
	)

	// Register "EMPNULLABLES" table with nullable columns.
	mkTable(cat, "empnullables",
		mkColumn("empno", tuple.INT64),
		mkColumn("ename", tuple.STRING),
		mkColumn("job", tuple.STRING),
		mkColumn("mgr", tuple.INT64),
		mkColumn("hiredate", tuple.TIMESTAMP),
		mkColumn("sal", tuple.INT64),
		mkColumn("comm", tuple.INT64),
		mkColumn("deptno", tuple.INT64),
		mkColumn("slacker", tuple.BOOL),
	)

	// Register "EMPDEFAULTS" table with default values for some columns.
	mkTable(cat, "empdefaults",
		mkColumn("empno", tuple.INT64),
		mkColumn("ename", tuple.STRING),
		mkColumn("job", tuple.STRING),
		mkColumn("mgr", tuple.INT64),
		mkColumn("hiredate", tuple.TIMESTAMP),
		mkColumn("sal", tuple.INT64),
		mkColumn("comm", tuple.INT64),
		mkColumn("deptno", tuple.INT64),
		mkColumn("slacker", tuple.BOOL),
	)

	// Register "EMP_B" table. As "EMP", birth with a "BIRTHDATE" column.
	mkTable(cat, "emp_b",
		mkColumn("empno", tuple.INT64),
		mkColumn("ename", tuple.STRING),
		mkColumn("job", tuple.STRING),
		mkColumn("mgr", tuple.INT64),
		mkColumn("hiredate", tuple.TIMESTAMP),
		mkColumn("sal", tuple.INT64),
		mkColumn("comm", tuple.INT64),
		mkColumn("deptno", tuple.INT64),
		mkColumn("slacker", tuple.BOOL),
		mkColumn("birthdate", tuple.DATE),
	)

	// Register "DEPT" table.
	mkTable(cat, "dept",
		mkColumn("deptno", tuple.INT64),
		mkColumn("name", tuple.STRING),
	)

	// Register "BONUS" table.
	mkTable(cat, "bonus",
		mkColumn("ename", tuple.STRING),
		mkColumn("job", tuple.STRING),
		mkColumn("sal", tuple.INT64),
		mkColumn("comm", tuple.INT64),
	)

	// Register "SALGRADE" table.
	mkTable(cat, "salgrade",
		mkColumn("grade", tuple.INT64),
		mkColumn("losal", tuple.INT64),
		mkColumn("hisal", tuple.INT64),
	)

	// Register "PRODUCTS" table.
	mkTable(cat, "products",
		mkColumn("productid", tuple.INT64),
		mkColumn("name", tuple.STRING),
		mkColumn("supplierid", tuple.INT64),
	)

	// Register "PRODUCTS_TEMPORAL" table.
	mkTable(cat, "products_temporal",
		mkColumn("productid", tuple.INT64),
		mkColumn("name", tuple.STRING),
		mkColumn("supplierid", tuple.INT64),
		mkColumn("sys_start", tuple.TIMESTAMP),
		mkColumn("sys_end", tuple.TIMESTAMP),
	)

	// Register "SUPPLIERS" table.
	mkTable(cat, "suppliers",
		mkColumn("supplierid", tuple.INT64),
		mkColumn("name", tuple.STRING),
		mkColumn("city", tuple.INT64),
	)

	cat.PutTableCardinality(cat.Table(RootDatabase, "emp"), 14)
	cat.PutTableCardinality(cat.Table(RootDatabase, "empnullables"), 14)
	cat.PutTableCardinality(cat.Table(RootDatabase, "empdefaults"), 14)
	cat.PutTableCardinality(cat.Table(RootDatabase, "emp_b"), 14)
	cat.PutTableCardinality(cat.Table(RootDatabase, "dept"), 4)
	cat.PutTableCardinality(cat.Table(RootDatabase, "dept_nested"), 4)
	cat.PutTableCardinality(cat.Table(RootDatabase, "bonus"), 0)
	cat.PutTableCardinality(cat.Table(RootDatabase, "salgrade"), 5)
	cat.PutTableCardinality(cat.Table(RootDatabase, "emp_address"), 26)
	cat.PutTableCardinality(cat.Table(RootDatabase, "products"), 200)
	cat.PutTableCardinality(cat.Table(RootDatabase, "products_temporal"), 200)
	cat.PutTableCardinality(cat.Table(RootDatabase, "suppliers"), 10)

	return cat
}

func mkTable(cat Catalog, name string, columns ...packedColumn) {
	var names tuple.Names
	var schema tuple.Schema
	for _, c := range columns {
		names = append(names, tuple.Name{Name: c.name})
		schema = append(schema, tuple.Column{Type: c.t})
	}
	cat.CreateTable(RootDatabase, name, names, schema, []int{0}, []int{0}, []int{})
}

func mkColumn(name string, t tuple.Type) packedColumn {
	return packedColumn{name, t}
}

type packedColumn struct {
	name string
	t    tuple.Type
}
