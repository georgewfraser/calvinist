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

func DefaultAnalyzerOptions() *zetasql.AnalyzerOptionsProto {
	defaultTimeZone := "UTC"
	return &zetasql.AnalyzerOptionsProto{
		DefaultTimezone: &defaultTimeZone,
		LanguageOptions: &zetasql.LanguageOptionsProto{
			EnabledLanguageFeatures: allFeatures(),
		},
	}
}

var globalSql zetasql.ZetaSqlLocalServiceClient

func MockZetaSql() zetasql.ZetaSqlLocalServiceClient {
	if globalSql == nil {
		docker := dockerClient()
		createZetaSqlServer(docker)
		conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
		if err != nil {
			panic(err)
		}
		globalSql = zetasql.NewZetaSqlLocalServiceClient(conn)
	}
	return globalSql
}

func allFeatures() []zetasql.LanguageFeature {
	return []zetasql.LanguageFeature{
		zetasql.LanguageFeature_FEATURE_DISALLOW_GROUP_BY_FLOAT,
		zetasql.LanguageFeature_FEATURE_TIMESTAMP_NANOS,
		zetasql.LanguageFeature_FEATURE_DML_UPDATE_WITH_JOIN,
		zetasql.LanguageFeature_FEATURE_TABLE_VALUED_FUNCTIONS,
		zetasql.LanguageFeature_FEATURE_CREATE_AGGREGATE_FUNCTION,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_FUNCTION,
		zetasql.LanguageFeature_FEATURE_TEMPLATE_FUNCTIONS,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_PARTITION_BY,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_CLUSTER_BY,
		zetasql.LanguageFeature_FEATURE_NUMERIC_TYPE,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_NOT_NULL,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_FIELD_ANNOTATIONS,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_AS_SELECT_COLUMN_LIST,
		zetasql.LanguageFeature_FEATURE_DISALLOW_NULL_PRIMARY_KEYS,
		zetasql.LanguageFeature_FEATURE_DISALLOW_PRIMARY_KEY_UPDATES,
		zetasql.LanguageFeature_FEATURE_TABLESAMPLE_FROM_TABLE_VALUED_FUNCTIONS,
		zetasql.LanguageFeature_FEATURE_ENCRYPTION,
		zetasql.LanguageFeature_FEATURE_GEOGRAPHY,
		zetasql.LanguageFeature_FEATURE_STRATIFIED_RESERVOIR_TABLESAMPLE,
		zetasql.LanguageFeature_FEATURE_FOREIGN_KEYS,
		zetasql.LanguageFeature_FEATURE_BETWEEN_UINT64_INT64,
		zetasql.LanguageFeature_FEATURE_CHECK_CONSTRAINT,
		zetasql.LanguageFeature_FEATURE_PARAMETERS_IN_GRANTEE_LIST,
		zetasql.LanguageFeature_FEATURE_NAMED_ARGUMENTS,
		zetasql.LanguageFeature_FEATURE_ALLOW_LEGACY_ROW_ACCESS_POLICY_SYNTAX,
		zetasql.LanguageFeature_FEATURE_CREATE_MATERIALIZED_VIEW_PARTITION_BY,
		zetasql.LanguageFeature_FEATURE_CREATE_MATERIALIZED_VIEW_CLUSTER_BY,
		zetasql.LanguageFeature_FEATURE_CREATE_EXTERNAL_TABLE_WITH_TABLE_ELEMENT_LIST,
		zetasql.LanguageFeature_FEATURE_CREATE_EXTERNAL_TABLE_WITH_PARTITION_BY,
		zetasql.LanguageFeature_FEATURE_CREATE_EXTERNAL_TABLE_WITH_CLUSTER_BY,
		zetasql.LanguageFeature_FEATURE_NUMERIC_COVAR_CORR_SIGNATURES,
		zetasql.LanguageFeature_FEATURE_NUMERIC_VARIANCE_STDDEV_SIGNATURES,
		zetasql.LanguageFeature_FEATURE_V_1_1_ORDER_BY_COLLATE,
		zetasql.LanguageFeature_FEATURE_V_1_1_WITH_ON_SUBQUERY,
		zetasql.LanguageFeature_FEATURE_V_1_1_SELECT_STAR_EXCEPT_REPLACE,
		zetasql.LanguageFeature_FEATURE_V_1_1_ORDER_BY_IN_AGGREGATE,
		zetasql.LanguageFeature_FEATURE_V_1_1_CAST_DIFFERENT_ARRAY_TYPES,
		zetasql.LanguageFeature_FEATURE_V_1_1_ARRAY_EQUALITY,
		zetasql.LanguageFeature_FEATURE_V_1_1_LIMIT_IN_AGGREGATE,
		zetasql.LanguageFeature_FEATURE_V_1_1_HAVING_IN_AGGREGATE,
		zetasql.LanguageFeature_FEATURE_V_1_1_NULL_HANDLING_MODIFIER_IN_AGGREGATE,
		zetasql.LanguageFeature_FEATURE_V_1_1_FOR_SYSTEM_TIME_AS_OF,
		zetasql.LanguageFeature_FEATURE_V_1_2_CIVIL_TIME,
		zetasql.LanguageFeature_FEATURE_V_1_2_SAFE_FUNCTION_CALL,
		zetasql.LanguageFeature_FEATURE_V_1_2_GROUP_BY_STRUCT,
		zetasql.LanguageFeature_FEATURE_V_1_2_PROTO_EXTENSIONS_WITH_NEW,
		zetasql.LanguageFeature_FEATURE_V_1_2_GROUP_BY_ARRAY,
		zetasql.LanguageFeature_FEATURE_V_1_2_PROTO_EXTENSIONS_WITH_SET,
		zetasql.LanguageFeature_FEATURE_V_1_2_CORRELATED_REFS_IN_NESTED_DML,
		zetasql.LanguageFeature_FEATURE_V_1_2_WEEK_WITH_WEEKDAY,
		zetasql.LanguageFeature_FEATURE_V_1_2_ARRAY_ELEMENTS_WITH_SET,
		zetasql.LanguageFeature_FEATURE_V_1_2_NESTED_UPDATE_DELETE_WITH_OFFSET,
		zetasql.LanguageFeature_FEATURE_V_1_2_GENERATED_COLUMNS,
		zetasql.LanguageFeature_FEATURE_V_1_3_PROTO_DEFAULT_IF_NULL,
		zetasql.LanguageFeature_FEATURE_V_1_3_EXTRACT_FROM_PROTO,
		zetasql.LanguageFeature_FEATURE_V_1_3_DISALLOW_PROTO3_HAS_SCALAR_FIELD,
		zetasql.LanguageFeature_FEATURE_V_1_3_ARRAY_ORDERING,
		zetasql.LanguageFeature_FEATURE_V_1_3_OMIT_INSERT_COLUMN_LIST,
		zetasql.LanguageFeature_FEATURE_V_1_3_IGNORE_PROTO3_USE_DEFAULTS,
		zetasql.LanguageFeature_FEATURE_V_1_3_REPLACE_FIELDS,
		zetasql.LanguageFeature_FEATURE_V_1_3_NULLS_FIRST_LAST_IN_ORDER_BY,
		zetasql.LanguageFeature_FEATURE_V_1_3_ALLOW_DASHES_IN_TABLE_NAME,
		zetasql.LanguageFeature_FEATURE_V_1_3_CONCAT_MIXED_TYPES,
	}
}

func AllFns() []zetasql.FunctionSignatureId {
	var fns []zetasql.FunctionSignatureId
	for id := range zetasql.FunctionSignatureId_name {
		fns = append(fns, zetasql.FunctionSignatureId(id))
	}
	return fns
}

func dockerClient() *client.Client {
	docker, err := client.NewEnvClient()
	if err != nil {
		panic(err)
	}
	return docker
}

func createZetaSqlServer(docker *client.Client) string {
	if id := alreadyRunning(docker); id != "" {
		return id
	}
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

func alreadyRunning(docker *client.Client) string {
	filterName := filters.NewArgs()
	filterName.Add("name", "test-zetasql-server")
	existing, err := docker.ContainerList(context.Background(), types.ContainerListOptions{Filters: filterName, All: true})
	if err != nil {
		panic(err)
	}
	for _, container := range existing {
		return container.ID
	}
	return ""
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
