package zclient

import (
	"context"
	"log"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/georgewfraser/calvinist/zetasql"
	"google.golang.org/grpc"
)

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

	return catalog(customer, person, store)
}

func MockZetaSql() (sql zetasql.ZetaSqlLocalServiceClient, cleanup func()) {
	docker := dockerClient()
	container := createZetaSqlServer(docker)
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		panic(err)
	}
	sql = zetasql.NewZetaSqlLocalServiceClient(conn)
	cleanup = func() {
		cleanupContainer(docker, container)
		conn.Close()
	}
	return
}

func catalog(tables ...*zetasql.SimpleTableProto) *zetasql.SimpleCatalogProto {
	return &zetasql.SimpleCatalogProto{
		Table: tables,
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			IncludeFunctionIds: allFns(),
		},
	}
}

func allFns() []zetasql.FunctionSignatureId {
	var fns []zetasql.FunctionSignatureId
	for id := range zetasql.FunctionSignatureId_name {
		fns = append(fns, zetasql.FunctionSignatureId(id))
	}
	return fns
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
