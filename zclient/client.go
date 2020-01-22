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

func EmptyCatalog() *zetasql.SimpleCatalogProto {
	return &zetasql.SimpleCatalogProto{
		BuiltinFunctionOptions: &zetasql.ZetaSQLBuiltinFunctionOptionsProto{
			IncludeFunctionIds: allFns(),
			LanguageOptions: &zetasql.LanguageOptionsProto{
				EnabledLanguageFeatures: allFeatures(),
			},
		},
	}
}

// TODO it would be better if there was just 1 way
func DefaultCatalog(name string, tables ...*zetasql.SimpleTableProto) *zetasql.SimpleCatalogProto {
	cat := EmptyCatalog()
	cat.Name = &name
	cat.Table = tables
	return cat
}

func Split(sqlScript string) ([]string, error) {
	var stmts []string
	var since int32
	for since < int32(len(sqlScript)) {
		until, err := nextStatement(sqlScript, since)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, sqlScript[since:until])
		since = until
	}
	return stmts, nil
}

func nextStatement(sqlScript string, since int32) (int32, error) {
	resp, err := singleton().ExtractTableNamesFromNextStatement(context.Background(), &zetasql.ExtractTableNamesFromNextStatementRequest{
		ParseResumeLocation: &zetasql.ParseResumeLocationProto{
			Input:        &sqlScript,
			BytePosition: &since,
		},
		Options: &zetasql.LanguageOptionsProto{
			EnabledLanguageFeatures: allFeatures(),
		},
	})
	if err != nil {
		return since, err
	}
	return *resp.ResumeBytePosition, nil
}

func Analyze(sql string, cat *zetasql.SimpleCatalogProto) (*zetasql.AnyResolvedStatementProto, error) {
	// TODO use SupportedStatementKinds to reject unsupported features
	resp, err := singleton().Analyze(context.Background(), &zetasql.AnalyzeRequest{
		SimpleCatalog: cat,
		Options: &zetasql.AnalyzerOptionsProto{
			DefaultTimezone: &defaultTimeZone,
			LanguageOptions: &zetasql.LanguageOptionsProto{
				EnabledLanguageFeatures: allFeatures(),
			},
		},
		Target: &zetasql.AnalyzeRequest_SqlStatement{
			SqlStatement: sql,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp.GetResolvedStatement(), nil
}

var defaultTimeZone = "UTC"

var sqlSingleton zetasql.ZetaSqlLocalServiceClient

func singleton() zetasql.ZetaSqlLocalServiceClient {
	if sqlSingleton == nil {
		docker := dockerClient()
		createZetaSqlServer(docker)
		conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
		if err != nil {
			panic(err)
		}
		sqlSingleton = zetasql.NewZetaSqlLocalServiceClient(conn)
	}
	return sqlSingleton
}

func allFeatures() []zetasql.LanguageFeature {
	return []zetasql.LanguageFeature{
		zetasql.LanguageFeature_FEATURE_TIMESTAMP_NANOS,
		zetasql.LanguageFeature_FEATURE_DML_UPDATE_WITH_JOIN,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_PARTITION_BY,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_CLUSTER_BY,
		zetasql.LanguageFeature_FEATURE_NUMERIC_TYPE,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_NOT_NULL,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_FIELD_ANNOTATIONS,
		zetasql.LanguageFeature_FEATURE_CREATE_TABLE_AS_SELECT_COLUMN_LIST,
		zetasql.LanguageFeature_FEATURE_DISALLOW_NULL_PRIMARY_KEYS,
		zetasql.LanguageFeature_FEATURE_DISALLOW_PRIMARY_KEY_UPDATES,
		zetasql.LanguageFeature_FEATURE_PARAMETERS_IN_GRANTEE_LIST,
		zetasql.LanguageFeature_FEATURE_NAMED_ARGUMENTS,
		zetasql.LanguageFeature_FEATURE_V_1_1_SELECT_STAR_EXCEPT_REPLACE,
		zetasql.LanguageFeature_FEATURE_V_1_2_CORRELATED_REFS_IN_NESTED_DML,
		zetasql.LanguageFeature_FEATURE_V_1_2_WEEK_WITH_WEEKDAY,
		zetasql.LanguageFeature_FEATURE_V_1_3_OMIT_INSERT_COLUMN_LIST,
		zetasql.LanguageFeature_FEATURE_V_1_3_NULLS_FIRST_LAST_IN_ORDER_BY,
		zetasql.LanguageFeature_FEATURE_V_1_3_CONCAT_MIXED_TYPES,
	}
}

func allFns() []zetasql.FunctionSignatureId {
	return []zetasql.FunctionSignatureId{
		zetasql.FunctionSignatureId_FN_ADD_DOUBLE,
		zetasql.FunctionSignatureId_FN_ADD_INT64,
		zetasql.FunctionSignatureId_FN_ADD_NUMERIC,
		zetasql.FunctionSignatureId_FN_AND,
		zetasql.FunctionSignatureId_FN_CASE_NO_VALUE,
		zetasql.FunctionSignatureId_FN_CASE_WITH_VALUE,
		zetasql.FunctionSignatureId_FN_DIVIDE_DOUBLE,
		zetasql.FunctionSignatureId_FN_DIVIDE_NUMERIC,
		zetasql.FunctionSignatureId_FN_GREATER,
		zetasql.FunctionSignatureId_FN_GREATER_OR_EQUAL,
		zetasql.FunctionSignatureId_FN_LESS,
		zetasql.FunctionSignatureId_FN_LESS_OR_EQUAL,
		zetasql.FunctionSignatureId_FN_EQUAL,
		zetasql.FunctionSignatureId_FN_STRING_LIKE,
		zetasql.FunctionSignatureId_FN_IN,
		zetasql.FunctionSignatureId_FN_BETWEEN,
		zetasql.FunctionSignatureId_FN_IS_NULL,
		zetasql.FunctionSignatureId_FN_MULTIPLY_DOUBLE,
		zetasql.FunctionSignatureId_FN_MULTIPLY_INT64,
		zetasql.FunctionSignatureId_FN_MULTIPLY_NUMERIC,
		zetasql.FunctionSignatureId_FN_NOT,
		zetasql.FunctionSignatureId_FN_NOT_EQUAL,
		zetasql.FunctionSignatureId_FN_OR,
		zetasql.FunctionSignatureId_FN_SUBTRACT_DOUBLE,
		zetasql.FunctionSignatureId_FN_SUBTRACT_INT64,
		zetasql.FunctionSignatureId_FN_SUBTRACT_NUMERIC,
		zetasql.FunctionSignatureId_FN_UNARY_MINUS_INT64,
		zetasql.FunctionSignatureId_FN_UNARY_MINUS_DOUBLE,
		zetasql.FunctionSignatureId_FN_UNARY_MINUS_NUMERIC,
		// Bitwise unary operators.
		zetasql.FunctionSignatureId_FN_BITWISE_NOT_INT64,
		// Bitwise binary operators.
		zetasql.FunctionSignatureId_FN_BITWISE_OR_INT64,
		zetasql.FunctionSignatureId_FN_BITWISE_XOR_INT64,
		zetasql.FunctionSignatureId_FN_BITWISE_AND_INT64,
		// For all bitwise shift operators, the second argument has int64 type.
		// Expected behavior of bitwise shift operations:
		// * Shifting by a negative offset is an error.
		// * Shifting right on signed values does not do sign extension.
		zetasql.FunctionSignatureId_FN_BITWISE_LEFT_SHIFT_INT64,
		zetasql.FunctionSignatureId_FN_BITWISE_RIGHT_SHIFT_INT64,
		// BIT_COUNT functions.
		zetasql.FunctionSignatureId_FN_BIT_COUNT_INT64,
		// String functions
		zetasql.FunctionSignatureId_FN_CONCAT_STRING,
		zetasql.FunctionSignatureId_FN_STRPOS_STRING,
		zetasql.FunctionSignatureId_FN_LOWER_STRING,
		zetasql.FunctionSignatureId_FN_UPPER_STRING,
		zetasql.FunctionSignatureId_FN_LENGTH_STRING,
		zetasql.FunctionSignatureId_FN_STARTS_WITH_STRING,
		zetasql.FunctionSignatureId_FN_ENDS_WITH_STRING,
		zetasql.FunctionSignatureId_FN_SUBSTR_STRING,
		zetasql.FunctionSignatureId_FN_TRIM_STRING,
		zetasql.FunctionSignatureId_FN_LTRIM_STRING,
		zetasql.FunctionSignatureId_FN_RTRIM_STRING,
		zetasql.FunctionSignatureId_FN_REPLACE_STRING,
		zetasql.FunctionSignatureId_FN_REGEXP_EXTRACT_STRING,
		zetasql.FunctionSignatureId_FN_REGEXP_REPLACE_STRING,
		zetasql.FunctionSignatureId_FN_REGEXP_EXTRACT_ALL_STRING,
		zetasql.FunctionSignatureId_FN_BYTE_LENGTH_STRING,
		zetasql.FunctionSignatureId_FN_CHAR_LENGTH_STRING,
		zetasql.FunctionSignatureId_FN_SPLIT_STRING,
		zetasql.FunctionSignatureId_FN_REGEXP_CONTAINS_STRING,
		zetasql.FunctionSignatureId_FN_TO_BASE64,
		zetasql.FunctionSignatureId_FN_FROM_BASE64,
		zetasql.FunctionSignatureId_FN_TO_HEX,
		zetasql.FunctionSignatureId_FN_FROM_HEX,
		zetasql.FunctionSignatureId_FN_LPAD_STRING,
		zetasql.FunctionSignatureId_FN_RPAD_STRING,
		zetasql.FunctionSignatureId_FN_REPEAT_STRING,
		zetasql.FunctionSignatureId_FN_REVERSE_STRING,
		// Control flow functions
		zetasql.FunctionSignatureId_FN_IF,
		// Coalesce is used to express the output join column in FULL JOIN.
		zetasql.FunctionSignatureId_FN_COALESCE,
		zetasql.FunctionSignatureId_FN_IFNULL,
		// Time functions
		zetasql.FunctionSignatureId_FN_DATE_ADD_DATE,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_ADD,
		zetasql.FunctionSignatureId_FN_DATE_DIFF_DATE,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_DIFF,
		zetasql.FunctionSignatureId_FN_DATE_SUB_DATE,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_SUB,
		zetasql.FunctionSignatureId_FN_DATE_TRUNC_DATE,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_TRUNC,
		zetasql.FunctionSignatureId_FN_DATE_FROM_UNIX_DATE,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_INT64_SECONDS,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_INT64_MILLIS,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_INT64_MICROS,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_SECONDS_INT64,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_SECONDS_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_MILLIS_INT64,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_MILLIS_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_MICROS_INT64,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_UNIX_MICROS_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_UNIX_DATE,
		zetasql.FunctionSignatureId_FN_UNIX_SECONDS_FROM_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_UNIX_MILLIS_FROM_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_UNIX_MICROS_FROM_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_DATE_FROM_YEAR_MONTH_DAY,
		zetasql.FunctionSignatureId_FN_TIMESTAMP_FROM_STRING,
		// Signatures for extracting date parts, taking a date/timestamp
		// and the target date part as arguments.
		zetasql.FunctionSignatureId_FN_EXTRACT_FROM_DATE,
		zetasql.FunctionSignatureId_FN_EXTRACT_FROM_TIMESTAMP,
		// TIMESTAMP.
		zetasql.FunctionSignatureId_FN_EXTRACT_DATE_FROM_TIMESTAMP,
		// Math functions
		zetasql.FunctionSignatureId_FN_ABS_INT64,
		zetasql.FunctionSignatureId_FN_ABS_DOUBLE,
		zetasql.FunctionSignatureId_FN_ABS_NUMERIC,
		zetasql.FunctionSignatureId_FN_SIGN_INT64,
		zetasql.FunctionSignatureId_FN_SIGN_DOUBLE,
		zetasql.FunctionSignatureId_FN_SIGN_NUMERIC,
		zetasql.FunctionSignatureId_FN_ROUND_DOUBLE,
		zetasql.FunctionSignatureId_FN_ROUND_NUMERIC,
		zetasql.FunctionSignatureId_FN_ROUND_WITH_DIGITS_DOUBLE,
		zetasql.FunctionSignatureId_FN_ROUND_WITH_DIGITS_NUMERIC,
		zetasql.FunctionSignatureId_FN_TRUNC_DOUBLE,
		zetasql.FunctionSignatureId_FN_TRUNC_NUMERIC,
		zetasql.FunctionSignatureId_FN_TRUNC_WITH_DIGITS_DOUBLE,
		zetasql.FunctionSignatureId_FN_TRUNC_WITH_DIGITS_NUMERIC,
		zetasql.FunctionSignatureId_FN_CEIL_DOUBLE,
		zetasql.FunctionSignatureId_FN_CEIL_NUMERIC,
		zetasql.FunctionSignatureId_FN_FLOOR_DOUBLE,
		zetasql.FunctionSignatureId_FN_FLOOR_NUMERIC,
		zetasql.FunctionSignatureId_FN_MOD_INT64,
		zetasql.FunctionSignatureId_FN_MOD_NUMERIC,
		zetasql.FunctionSignatureId_FN_DIV_INT64,
		zetasql.FunctionSignatureId_FN_DIV_NUMERIC,
		zetasql.FunctionSignatureId_FN_IS_INF,
		zetasql.FunctionSignatureId_FN_IS_NAN,
		zetasql.FunctionSignatureId_FN_GREATEST,
		zetasql.FunctionSignatureId_FN_LEAST,
		zetasql.FunctionSignatureId_FN_SQRT_DOUBLE,
		zetasql.FunctionSignatureId_FN_POW_DOUBLE,
		zetasql.FunctionSignatureId_FN_POW_NUMERIC,
		zetasql.FunctionSignatureId_FN_EXP_DOUBLE,
		zetasql.FunctionSignatureId_FN_NATURAL_LOGARITHM_DOUBLE,
		zetasql.FunctionSignatureId_FN_DECIMAL_LOGARITHM_DOUBLE,
		zetasql.FunctionSignatureId_FN_LOGARITHM_DOUBLE,
		zetasql.FunctionSignatureId_FN_COS_DOUBLE,
		zetasql.FunctionSignatureId_FN_COSH_DOUBLE,
		zetasql.FunctionSignatureId_FN_ACOS_DOUBLE,
		zetasql.FunctionSignatureId_FN_ACOSH_DOUBLE,
		zetasql.FunctionSignatureId_FN_SIN_DOUBLE,
		zetasql.FunctionSignatureId_FN_SINH_DOUBLE,
		zetasql.FunctionSignatureId_FN_ASIN_DOUBLE,
		zetasql.FunctionSignatureId_FN_ASINH_DOUBLE,
		zetasql.FunctionSignatureId_FN_TAN_DOUBLE,
		zetasql.FunctionSignatureId_FN_TANH_DOUBLE,
		zetasql.FunctionSignatureId_FN_ATAN_DOUBLE,
		zetasql.FunctionSignatureId_FN_ATANH_DOUBLE,
		zetasql.FunctionSignatureId_FN_ATAN2_DOUBLE,
		// Non-deterministic functions
		zetasql.FunctionSignatureId_FN_CURRENT_DATE,
		zetasql.FunctionSignatureId_FN_CURRENT_TIMESTAMP,
		zetasql.FunctionSignatureId_FN_RAND,
		// Aggregate functions
		// TODO these are still not implemented in exec
		zetasql.FunctionSignatureId_FN_COUNT_STAR,
		zetasql.FunctionSignatureId_FN_ANY_VALUE,
		zetasql.FunctionSignatureId_FN_ARRAY_AGG,
		zetasql.FunctionSignatureId_FN_ARRAY_CONCAT_AGG,
		zetasql.FunctionSignatureId_FN_AVG_INT64,
		zetasql.FunctionSignatureId_FN_AVG_DOUBLE,
		zetasql.FunctionSignatureId_FN_AVG_NUMERIC,
		zetasql.FunctionSignatureId_FN_COUNT,
		zetasql.FunctionSignatureId_FN_MAX,
		zetasql.FunctionSignatureId_FN_MIN,
		zetasql.FunctionSignatureId_FN_STRING_AGG_STRING,
		zetasql.FunctionSignatureId_FN_STRING_AGG_DELIM_STRING,
		zetasql.FunctionSignatureId_FN_STRING_AGG_BYTES,
		zetasql.FunctionSignatureId_FN_STRING_AGG_DELIM_BYTES,
		zetasql.FunctionSignatureId_FN_SUM_INT64,
		zetasql.FunctionSignatureId_FN_SUM_DOUBLE,
		zetasql.FunctionSignatureId_FN_SUM_NUMERIC,
		zetasql.FunctionSignatureId_FN_BIT_AND_INT64,
		zetasql.FunctionSignatureId_FN_BIT_OR_INT64,
		zetasql.FunctionSignatureId_FN_BIT_XOR_INT64,
		zetasql.FunctionSignatureId_FN_LOGICAL_AND,
		zetasql.FunctionSignatureId_FN_LOGICAL_OR,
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
		if container.State != "running" {
			docker.ContainerRestart(context.Background(), container.ID, nil)
		}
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
