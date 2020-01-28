package meta

import "github.com/georgewfraser/calvinist/store"

func AdventureWorks(store store.Interface) Catalog {
	cat := New(store)

	accountNumber := mkColumn("account_number", INT64)
	customerID := mkColumn("customer_id", INT64)
	firstName := mkColumn("first_name", STRING)
	lastName := mkColumn("last_name", STRING)
	modifiedDate := mkColumn("modified_date", TIMESTAMP)
	name := mkColumn("name", STRING)
	personID := mkColumn("person_id", INT64)
	storeID := mkColumn("store_id", INT64)

	mkTable(cat, "customer", customerID, personID, storeID, accountNumber, modifiedDate)
	mkTable(cat, "person", personID, firstName, lastName, modifiedDate)
	mkTable(cat, "store", storeID, name, modifiedDate)

	var table int64
	table = cat.Table("customer")
	cat.CreateIndex(table, cat.Column(table, "customer_id"))
	cat.CreateIndex(table, cat.Column(table, "person_id"))
	cat.CreateIndex(table, cat.Column(table, "store_id"))
	cat.PutTableCardinality(table, 1000000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "customer_id"), 1000000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "person_id"), 100000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "store_id"), 1000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "account_number"), 1000000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "modified_date"), 1000000)
	table = cat.Table("person")
	cat.CreateIndex(table, cat.Column(table, "person_id"))
	cat.PutTableCardinality(table, 100000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "person_id"), 100000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "first_name"), 10000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "last_name"), 10000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "modified_date"), 100000)
	table = cat.Table("store")
	cat.CreateIndex(table, cat.Column(table, "store_id"))
	cat.PutTableCardinality(table, 1000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "store_id"), 1000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "name"), 1000)
	cat.PutColumnUniqueCardinality(table, cat.Column(table, "modified_date"), 1000)

	return cat
}

func Calcite(store store.Interface) Catalog {
	cat := New(store)

	// Register "EMP" table.
	mkTable(cat, "emp",
		mkColumn("empno", INT64),
		mkColumn("ename", STRING),
		mkColumn("job", STRING),
		mkColumn("mgr", INT64),
		mkColumn("hiredate", TIMESTAMP),
		mkColumn("sal", INT64),
		mkColumn("comm", INT64),
		mkColumn("deptno", INT64),
		mkColumn("slacker", BOOL),
	)

	// Register "EMPNULLABLES" table with nullable columns.
	mkTable(cat, "empnullables",
		mkColumn("empno", INT64),
		mkColumn("ename", STRING),
		mkColumn("job", STRING),
		mkColumn("mgr", INT64),
		mkColumn("hiredate", TIMESTAMP),
		mkColumn("sal", INT64),
		mkColumn("comm", INT64),
		mkColumn("deptno", INT64),
		mkColumn("slacker", BOOL),
	)

	// Register "EMPDEFAULTS" table with default values for some columns.
	mkTable(cat, "empdefaults",
		mkColumn("empno", INT64),
		mkColumn("ename", STRING),
		mkColumn("job", STRING),
		mkColumn("mgr", INT64),
		mkColumn("hiredate", TIMESTAMP),
		mkColumn("sal", INT64),
		mkColumn("comm", INT64),
		mkColumn("deptno", INT64),
		mkColumn("slacker", BOOL),
	)

	// Register "EMP_B" table. As "EMP", birth with a "BIRTHDATE" column.
	mkTable(cat, "emp_b",
		mkColumn("empno", INT64),
		mkColumn("ename", STRING),
		mkColumn("job", STRING),
		mkColumn("mgr", INT64),
		mkColumn("hiredate", TIMESTAMP),
		mkColumn("sal", INT64),
		mkColumn("comm", INT64),
		mkColumn("deptno", INT64),
		mkColumn("slacker", BOOL),
		mkColumn("birthdate", DATE),
	)

	// Register "DEPT" table.
	mkTable(cat, "dept",
		mkColumn("deptno", INT64),
		mkColumn("name", STRING),
	)

	// Register "BONUS" table.
	mkTable(cat, "bonus",
		mkColumn("ename", STRING),
		mkColumn("job", STRING),
		mkColumn("sal", INT64),
		mkColumn("comm", INT64),
	)

	// Register "SALGRADE" table.
	mkTable(cat, "salgrade",
		mkColumn("grade", INT64),
		mkColumn("losal", INT64),
		mkColumn("hisal", INT64),
	)

	// Register "PRODUCTS" table.
	mkTable(cat, "products",
		mkColumn("productid", INT64),
		mkColumn("name", STRING),
		mkColumn("supplierid", INT64),
	)

	// Register "PRODUCTS_TEMPORAL" table.
	mkTable(cat, "products_temporal",
		mkColumn("productid", INT64),
		mkColumn("name", STRING),
		mkColumn("supplierid", INT64),
		mkColumn("sys_start", TIMESTAMP),
		mkColumn("sys_end", TIMESTAMP),
	)

	// Register "SUPPLIERS" table.
	mkTable(cat, "suppliers",
		mkColumn("supplierid", INT64),
		mkColumn("name", STRING),
		mkColumn("city", INT64),
	)

	cat.PutTableCardinality(cat.Table("emp"), 14)
	cat.PutTableCardinality(cat.Table("empnullables"), 14)
	cat.PutTableCardinality(cat.Table("empdefaults"), 14)
	cat.PutTableCardinality(cat.Table("emp_b"), 14)
	cat.PutTableCardinality(cat.Table("dept"), 4)
	cat.PutTableCardinality(cat.Table("dept_nested"), 4)
	cat.PutTableCardinality(cat.Table("bonus"), 0)
	cat.PutTableCardinality(cat.Table("salgrade"), 5)
	cat.PutTableCardinality(cat.Table("emp_address"), 26)
	cat.PutTableCardinality(cat.Table("products"), 200)
	cat.PutTableCardinality(cat.Table("products_temporal"), 200)
	cat.PutTableCardinality(cat.Table("suppliers"), 10)

	return cat
}

func mkTable(cat Catalog, name string, columns ...Column) {
	cat.CreateTable([]string{name}, columns, []int{0}, []int{0}, []int{})
}

func mkColumn(name string, t Type) Column {
	return Column{name, t, false}
}
