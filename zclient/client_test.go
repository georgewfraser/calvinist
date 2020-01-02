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
	query := `select 1 from customer c1 where c1.customer_id in (select max(c2.customer_id) from customer c2 where c1.store_id = c2.store_id group by c2.account_number)`
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: query}
	req.SimpleCatalog, _ = zclient.AdventureWorks()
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
