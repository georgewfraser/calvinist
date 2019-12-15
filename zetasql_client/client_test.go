package zetasql_client

import (
	"context"
	"testing"

	"github.com/georgewfraser/calvinist/zetasql"
	"google.golang.org/grpc"
)

func TestClient(t *testing.T) {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	client := zetasql.NewZetaSqlLocalServiceClient(conn)
	query := "select 1 from foo"
	req := &zetasql.FormatSqlRequest{Sql: &query}
	resp, err := client.FormatSql(context.Background(), req)
	if err != nil {
		panic(err)
	}
	println(*resp.Sql)
}
