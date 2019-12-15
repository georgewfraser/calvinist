package zetasql_client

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
	"google.golang.org/grpc"
)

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
	client := zetasql.NewZetaSqlLocalServiceClient(conn)
	log.Print("invoke FormatSqlRequest")
	query := "select 1 from foobar"
	req := &zetasql.FormatSqlRequest{Sql: &query}
	resp, err := client.FormatSql(context.Background(), req)
	if err != nil {
		panic(err)
	}
	println(*resp.Sql)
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
