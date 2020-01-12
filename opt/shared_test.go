package opt

import (
	"io/ioutil"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type testCase struct {
	Query, Expect string
}

type testFile struct {
	Test []testCase
}

func (t testCase) String() string {
	var s strings.Builder
	s.WriteString("[[test]]\n")
	t.Query = strings.TrimSpace(t.Query)
	if strings.ContainsRune(t.Query, '\n') {
		// query = '''
		s.WriteString("query = '''\n")
		s.WriteString(t.Query)
		s.WriteString("\n'''\n")
	} else {
		// query = '_'
		s.WriteString("query = '")
		s.WriteString(t.Query)
		s.WriteString("'\n")
	}
	// expect = '''
	t.Expect = strings.TrimSpace(t.Expect)
	s.WriteString("expect = '''\n")
	s.WriteString(t.Expect)
	s.WriteString("\n'''\n")
	return s.String()
}

func parseTestCases(file string) []testCase {
	var tests testFile
	bs, err := ioutil.ReadFile(file)
	if err != nil {
		panic(err)
	}
	err = toml.Unmarshal(bs, &tests)
	if err != nil {
		panic(err)
	}
	for _, t := range tests.Test {
		t.Expect = strings.TrimSpace(t.Expect)
	}
	return tests.Test
}

func AdventureWorks() (*zetasql.SimpleCatalogProto, Stats) {
	accountNumber := column("account_number", zetasql.TypeKind_TYPE_UINT64)
	customerID := column("customer_id", zetasql.TypeKind_TYPE_UINT64)
	firstName := column("first_name", zetasql.TypeKind_TYPE_STRING)
	lastName := column("last_name", zetasql.TypeKind_TYPE_STRING)
	modifiedDate := column("modified_date", zetasql.TypeKind_TYPE_TIMESTAMP)
	name := column("name", zetasql.TypeKind_TYPE_STRING)
	personID := column("person_id", zetasql.TypeKind_TYPE_UINT64)
	storeID := column("store_id", zetasql.TypeKind_TYPE_UINT64)

	customer := table("customer", customerID, personID, storeID, accountNumber, modifiedDate)
	person := table("person", personID, firstName, lastName, modifiedDate)
	store := table("store", storeID, name, modifiedDate)

	schema := catalog("example", customer, person, store)

	var stats Stats
	stats.TableCardinality = map[string]int64{
		"customer": 1000000,
		"person":   100000,
		"store":    1000,
	}
	stats.ColumnUniqueCardinality = map[string]int64{
		"customer.customer_id":    1000000,
		"customer.person_id":      100000,
		"customer.store_id":       1000,
		"customer.account_number": 1000000,
		"customer.modified_date":  1000000,
		"person.person_id":        100000,
		"person.first_name":       10000,
		"person.last_name":        10000,
		"person.modified_date":    100000,
		"store.storeID":           1000,
		"store.name":              1000,
		"store.modified_date":     1000,
	}

	return schema, stats
}

func Calcite() (*zetasql.SimpleCatalogProto, Stats) {

	// Register "EMP" table.
	empTable :=
		table("emp",
			column("empno", zetasql.TypeKind_TYPE_INT32),
			column("ename", zetasql.TypeKind_TYPE_STRING),
			column("job", zetasql.TypeKind_TYPE_STRING),
			column("mgr", zetasql.TypeKind_TYPE_INT32),
			column("hiredate", zetasql.TypeKind_TYPE_TIMESTAMP),
			column("sal", zetasql.TypeKind_TYPE_INT32),
			column("comm", zetasql.TypeKind_TYPE_INT32),
			column("deptno", zetasql.TypeKind_TYPE_INT32),
			column("slacker", zetasql.TypeKind_TYPE_BOOL),
		)

	// Register "EMPNULLABLES" table with nullable columns.
	empNullablesTable :=
		table("empnullables",
			column("empno", zetasql.TypeKind_TYPE_INT32),
			column("ename", zetasql.TypeKind_TYPE_STRING),
			column("job", zetasql.TypeKind_TYPE_STRING),
			column("mgr", zetasql.TypeKind_TYPE_INT32),
			column("hiredate", zetasql.TypeKind_TYPE_TIMESTAMP),
			column("sal", zetasql.TypeKind_TYPE_INT32),
			column("comm", zetasql.TypeKind_TYPE_INT32),
			column("deptno", zetasql.TypeKind_TYPE_INT32),
			column("slacker", zetasql.TypeKind_TYPE_BOOL),
		)

	// Register "EMPDEFAULTS" table with default values for some columns.
	empDefaultsTable :=
		table("empdefaults",
			column("empno", zetasql.TypeKind_TYPE_INT32),
			column("ename", zetasql.TypeKind_TYPE_STRING),
			column("job", zetasql.TypeKind_TYPE_STRING),
			column("mgr", zetasql.TypeKind_TYPE_INT32),
			column("hiredate", zetasql.TypeKind_TYPE_TIMESTAMP),
			column("sal", zetasql.TypeKind_TYPE_INT32),
			column("comm", zetasql.TypeKind_TYPE_INT32),
			column("deptno", zetasql.TypeKind_TYPE_INT32),
			column("slacker", zetasql.TypeKind_TYPE_BOOL),
		)

	// Register "EMP_B" table. As "EMP", birth with a "BIRTHDATE" column.
	empBTable :=
		table("emp_b",
			column("empno", zetasql.TypeKind_TYPE_INT32),
			column("ename", zetasql.TypeKind_TYPE_STRING),
			column("job", zetasql.TypeKind_TYPE_STRING),
			column("mgr", zetasql.TypeKind_TYPE_INT32),
			column("hiredate", zetasql.TypeKind_TYPE_TIMESTAMP),
			column("sal", zetasql.TypeKind_TYPE_INT32),
			column("comm", zetasql.TypeKind_TYPE_INT32),
			column("deptno", zetasql.TypeKind_TYPE_INT32),
			column("slacker", zetasql.TypeKind_TYPE_BOOL),
			column("birthdate", zetasql.TypeKind_TYPE_DATE),
		)

	// Register "DEPT" table.
	deptTable :=
		table("dept",
			column("deptno", zetasql.TypeKind_TYPE_INT32),
			column("name", zetasql.TypeKind_TYPE_STRING),
		)

	// Register "BONUS" table.
	bonusTable :=
		table("bonus",
			column("ename", zetasql.TypeKind_TYPE_STRING),
			column("job", zetasql.TypeKind_TYPE_STRING),
			column("sal", zetasql.TypeKind_TYPE_INT32),
			column("comm", zetasql.TypeKind_TYPE_INT32),
		)

	// Register "SALGRADE" table.
	salgradeTable :=
		table("salgrade",
			column("grade", zetasql.TypeKind_TYPE_INT32),
			column("losal", zetasql.TypeKind_TYPE_INT32),
			column("hisal", zetasql.TypeKind_TYPE_INT32),
		)

	// Register "PRODUCTS" table.
	productsTable :=
		table("products",
			column("productid", zetasql.TypeKind_TYPE_INT32),
			column("name", zetasql.TypeKind_TYPE_STRING),
			column("supplierid", zetasql.TypeKind_TYPE_INT32),
		)

	// Register "PRODUCTS_TEMPORAL" table.
	productsTemporalTable :=
		table("products_temporal",
			column("productid", zetasql.TypeKind_TYPE_INT32),
			column("name", zetasql.TypeKind_TYPE_STRING),
			column("supplierid", zetasql.TypeKind_TYPE_INT32),
			column("sys_start", zetasql.TypeKind_TYPE_TIMESTAMP),
			column("sys_end", zetasql.TypeKind_TYPE_TIMESTAMP),
		)

	// Register "SUPPLIERS" table.
	suppliersTable :=
		table("suppliers",
			column("supplierid", zetasql.TypeKind_TYPE_INT32),
			column("name", zetasql.TypeKind_TYPE_STRING),
			column("city", zetasql.TypeKind_TYPE_INT32),
		)

	salesSchema :=
		catalog("SALES",
			empTable,
			empNullablesTable,
			empDefaultsTable,
			empBTable,
			deptTable,
			bonusTable,
			salgradeTable,
			productsTable,
			productsTemporalTable,
			suppliersTable,
		)

	var stats Stats
	stats.TableCardinality = map[string]int64{
		"emp":               14,
		"empnullables":      14,
		"empdefaults":       14,
		"emp_b":             14,
		"dept":              4,
		"dept_nested":       4,
		"bonus":             0,
		"salgrade":          5,
		"emp_address":       26,
		"products":          200,
		"products_temporal": 200,
		"suppliers":         10,
	}
	stats.ColumnUniqueCardinality = map[string]int64{}

	return salesSchema, stats
}

func catalog(name string, tables ...*zetasql.SimpleTableProto) *zetasql.SimpleCatalogProto {
	return &zetasql.SimpleCatalogProto{
		Name:  &name,
		Table: tables,
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			LanguageOptions:    zclient.DefaultAnalyzerOptions().LanguageOptions,
			IncludeFunctionIds: zclient.AllFns(),
		},
	}
}

func parentCatalog(name string, catalogs ...*zetasql.SimpleCatalogProto) *zetasql.SimpleCatalogProto {
	return &zetasql.SimpleCatalogProto{
		Name:    &name,
		Catalog: catalogs,
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			LanguageOptions:    zclient.DefaultAnalyzerOptions().LanguageOptions,
			IncludeFunctionIds: zclient.AllFns(),
		},
	}
}

var tableCount int64 = 0

func table(name string, columns ...*zetasql.SimpleColumnProto) *zetasql.SimpleTableProto {
	id := tableCount
	tableCount++
	return &zetasql.SimpleTableProto{
		Name:            &name,
		Column:          columns,
		SerializationId: &id,
	}
}

func column(name string, typeKind zetasql.TypeKind) *zetasql.SimpleColumnProto {
	return &zetasql.SimpleColumnProto{
		Name: &name,
		Type: &zetasql.TypeProto{
			TypeKind: &typeKind,
		},
	}
}
