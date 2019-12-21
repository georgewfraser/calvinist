package zetasql_test

import (
	"context"
	"log"
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/georgewfraser/calvinist/zetasql"
	"github.com/gogo/protobuf/proto"
	"google.golang.org/grpc"
)

var sql zetasql.ZetaSqlLocalServiceClient

func TestClient(t *testing.T) {
	docker := dockerClient()
	container := createZetaSqlServer(docker)
	defer cleanupContainer(docker, container)
	log.Print("connect to zetasql server")
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	sql = zetasql.NewZetaSqlLocalServiceClient(conn)
	t.Run("FormatSql", testFormatSqlRequest)
	t.Run("Analyze", testAnalyze)
	t.Run("Evaluate", testEvaluate)
}

func testFormatSqlRequest(t *testing.T) {
	var req zetasql.FormatSqlRequest
	query := "select 1 from foobar"
	req.Sql = &query
	resp, err := sql.FormatSql(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	println(*resp.Sql)
}

func testAnalyze(t *testing.T) {
	var req zetasql.AnalyzeRequest
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: "select * from foo, bar where foo.id = bar.id"}
	id := column("id", zetasql.TypeKind_TYPE_INT64)
	foo := table("foo", id)
	bar := table("bar", id)
	req.SimpleCatalog = catalog(foo, bar)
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

func catalog(tables ...*zetasql.SimpleTableProto) *zetasql.SimpleCatalogProto {
	return &zetasql.SimpleCatalogProto{
		Table: tables,
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			IncludeFunctionIds: []zetasql.FunctionSignatureId{zetasql.FunctionSignatureId_FN_EQUAL},
		},
	}
}

func table(name string, columns ...*zetasql.SimpleColumnProto) *zetasql.SimpleTableProto {
	return &zetasql.SimpleTableProto{
		Name:   &name,
		Column: columns,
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

func dockerClient() *client.Client {
	docker, err := client.NewEnvClient()
	if err != nil {
		panic(err)
	}
	return docker
}

func createZetaSqlServer(docker *client.Client) string {
	removeExistingContainer(docker)
	log.Print("create test-zetasql-server container")
	exposedPorts, portMap, err := nat.ParsePortSpecs([]string{"127.0.0.1:50051:50051/tcp"})
	if err != nil {
		panic(err)
	}
	containerConfig := &container.Config{
		Image:        "gcr.io/analog-delight-604/zetasql-server:dev",
		ExposedPorts: exposedPorts,
	}
	hostConfig := &container.HostConfig{
		PortBindings: portMap,
	}
	container, err := docker.ContainerCreate(context.Background(), containerConfig, hostConfig, nil, "test-zetasql-server")
	if err != nil {
		panic(err)
	}
	log.Print("start container ", container.ID)
	err = docker.ContainerStart(context.Background(), container.ID, types.ContainerStartOptions{})
	if err != nil {
		panic(err)
	}
	return container.ID
}

func removeExistingContainer(docker *client.Client) {
	filterName := filters.NewArgs()
	filterName.Add("name", "test-zetasql-server")
	existing, err := docker.ContainerList(context.Background(), types.ContainerListOptions{Filters: filterName, All: true})
	if err != nil {
		panic(err)
	}
	for _, container := range existing {
		log.Print("remove existing container ", container.Names, container.Status)
		err := docker.ContainerRemove(context.Background(), container.ID, types.ContainerRemoveOptions{Force: true})
		if err != nil {
			panic(err)
		}
	}
}

func cleanupContainer(docker *client.Client, container string) {
	log.Print("kill and remove running container ", container)
	err := docker.ContainerRemove(context.Background(), container, types.ContainerRemoveOptions{Force: true})
	if err != nil {
		panic(err)
	}
}
