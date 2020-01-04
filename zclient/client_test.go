package zclient_test

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
	"github.com/gogo/protobuf/proto"
)

var sql zetasql.ZetaSqlLocalServiceClient

func TestClient(t *testing.T) {
	mockSql, cleanup := zclient.MockZetaSql()
	defer cleanup()
	sql = mockSql

	t.Run("FormatSql", testFormatSqlRequest)
	t.Run("Analyze", testAnalyze)
	t.Run("Evaluate", testEvaluate)
}

func testFormatSqlRequest(t *testing.T) {
	var req zetasql.FormatSqlRequest
	query := "select * from customer, store where customer.customer_id = 1 and store.store_id = 1"
	req.Sql = &query
	resp, err := sql.FormatSql(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	println(*resp.Sql)
}

func testAnalyze(t *testing.T) {
	var req zetasql.AnalyzeRequest
	query := `with foo as (select 1 as bar)
			  select * from (with foo as (select 2 as bar) select * from foo)`
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: query}
	req.SimpleCatalog = AdventureWorks()
	req.Options = zclient.DefaultAnalyzerOptions()
	resp, err := sql.Analyze(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	println(proto.MarshalTextString(resp))
}

func testEvaluate(t *testing.T) {
	var req zetasql.EvaluateRequest
	query := "1 + 1"
	req.Sql = &query
	resp, err := sql.Evaluate(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	println(resp.String())
}

func AdventureWorks() *zetasql.SimpleCatalogProto {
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

	return schema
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
