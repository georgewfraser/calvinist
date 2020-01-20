package exec

import (
	"context"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"math"
	"math/big"
	"math/rand"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

type MockFrame struct {
	now   time.Time
	rand  *rand.Rand
	slots map[Slot]interface{}
}

func (frame MockFrame) Now() time.Time {
	return frame.now
}

func (frame MockFrame) Rand() *rand.Rand {
	return frame.rand
}

func (frame MockFrame) Get(i Slot) interface{} {
	return frame.slots[i]
}
func (frame MockFrame) Set(i Slot, v interface{}) {
	frame.slots[i] = v
}
func (frame MockFrame) IsNull(i Slot) bool {
	return frame.slots[i] == nil
}
func (frame MockFrame) SetNull(i Slot) {
	frame.slots[i] = nil
}

type MockStore []struct{ key, value []byte }

func (store MockStore) Get([]byte) []byte {
	panic("TODO")
}
func (store MockStore) Next([]byte) (key, value []byte) {
	panic("TODO")
}

func TestInterpreter(t *testing.T) {
	sql := zclient.MockZetaSql()
	schema, stats := meta.AdventureWorks()
	var actual testFile
	for _, tt := range parseTestCases("./interpreter_test.toml") {
		query := analyzeQuery(sql, schema, tt.Query)
		optimized := optimizeQuery(stats, query)
		tuple := interpretQuery(query, optimized)
		normalizeExpect(tt.Expect)
		if !reflect.DeepEqual(tt.Expect, tuple) {
			t.Log(tt.Query)
			t.Error(fmt.Sprintf("\n%s\n%s", formatArray(tt.Expect), formatArray(tuple)))
		}
		actual.Test = append(actual.Test, testCase{tt.Query, tuple})
	}
	writeActual(actual, "./interpreter_test.x.toml")
}

func analyzeQuery(sql zetasql.ZetaSqlLocalServiceClient, schema *zetasql.SimpleCatalogProto, query string) *zetasql.AnyResolvedStatementProto {
	var req zetasql.AnalyzeRequest
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: query}
	req.Options = zclient.DefaultAnalyzerOptions()
	req.SimpleCatalog = schema
	resp, err := sql.Analyze(context.Background(), &req)
	if err != nil {
		panic(err)
	}
	return resp.GetResolvedStatement()
}

func optimizeQuery(stats meta.Stats, query *zetasql.AnyResolvedStatementProto) opt.OperatorExpr {
	var optimizer opt.Optimizer
	expr := opt.Convert(query)
	optimized, _ := optimizer.Optimize(expr, stats)
	return optimized
}

func interpretQuery(query *zetasql.AnyResolvedStatementProto, optimized opt.OperatorExpr) []interface{} {
	columns := query.Node.(*zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode).ResolvedQueryStmtNode.OutputColumnList
	interpreter := interpret(optimized)
	frame := MockFrame{time.Date(2020, 1, 1, 2, 3, 4, 0, time.UTC), rand.New(rand.NewSource(0)), make(map[Slot]interface{})}
	store := make(MockStore, 0)
	var tuple []interface{}
	interpreter.Execute(frame, store, func(frame Frame) {
		tuple = make([]interface{}, len(columns))
		for i, c := range columns {
			slot := Slot(*c.Column.ColumnId)
			tuple[i] = frame.Get(slot)
		}
	})
	normalizeTypes(tuple)
	validateTuple(tuple)
	return tuple
}

func writeActual(actual interface{}, file string) {
	out, err := os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		panic(err)
	}
	defer out.Close()
	encoder := toml.NewEncoder(out)
	encoder.Indent = ""
	err = encoder.Encode(actual)
	if err != nil {
		panic(err)
	}
}

func formatArray(tuple []interface{}) string {
	var join strings.Builder
	join.WriteString("[")
	for i, value := range tuple {
		join.WriteString(fmt.Sprintf("%v", value))
		if i < len(tuple)-1 {
			join.WriteString(", ")
		}
	}
	join.WriteString("]")
	return join.String()
}

func normalizeTypes(tuple []interface{}) {
	for i, value := range tuple {
		if value == nil {
			tuple[i] = "<nil>"
		}
		switch value := value.(type) {
		case float64:
			if math.IsInf(value, 1) {
				tuple[i] = "inf"
			} else if math.IsInf(value, -1) {
				tuple[i] = "-inf"
			} else if math.IsNaN(value) {
				tuple[i] = "nan"
			} else {
				tuple[i] = value
			}
		case time.Time:
			tuple[i] = value.UTC()
		case *big.Int:
			tuple[i] = float64(value.Int64()) / 1e9
		case []byte:
			var s strings.Builder
			e := base64.NewEncoder(base64.StdEncoding, &s)
			e.Write(value)
			e.Close()
			tuple[i] = s.String()
		}
	}
}

func normalizeExpect(expect []interface{}) {
	for i, each := range expect {
		switch each := each.(type) {
		case []interface{}:
			expect[i] = reifyArray(each)
		}
	}
}

func reifyArray(array []interface{}) interface{} {
	if len(array) == 0 {
		return array
	}
	switch array[0].(type) {
	case int64:
		typed := make([]int64, len(array))
		for i, each := range array {
			typed[i] = each.(int64)
		}
		return typed
	case bool:
		typed := make([]bool, len(array))
		for i, each := range array {
			typed[i] = each.(bool)
		}
		return typed
	case float64:
		typed := make([]float64, len(array))
		for i, each := range array {
			typed[i] = each.(float64)
		}
		return typed
	case string:
		typed := make([]string, len(array))
		for i, each := range array {
			typed[i] = each.(string)
		}
		return typed
	case []byte:
		typed := make([][]byte, len(array))
		for i, each := range array {
			typed[i] = each.([]byte)
		}
		return typed
	case time.Time:
		typed := make([]time.Time, len(array))
		for i, each := range array {
			typed[i] = each.(time.Time)
		}
		return typed
	case int32:
		typed := make([]int32, len(array))
		for i, each := range array {
			typed[i] = each.(int32)
		}
		return typed
	case big.Int:
		typed := make([]big.Int, len(array))
		for i, each := range array {
			typed[i] = each.(big.Int)
		}
		return typed
	default:
		panic(array[0])
	}
}

func validateTuple(tuple []interface{}) {
	if len(tuple) == 0 {
		return
	}
	first := reflect.TypeOf(tuple[0])
	for _, each := range tuple[1:] {
		if reflect.TypeOf(each).Kind() != first.Kind() {
			panic(fmt.Sprintf("%v contains mixed types", tuple))
		}
		switch each.(type) {
		case int64, bool, float64, string, []byte, time.Time, int32, big.Int, nil:
		case []int64, []bool, []float64, []string, [][]byte, []time.Time, []int32, []big.Int:
		default:
			panic(fmt.Sprintf("invalid type %v %T", each, each))
		}
	}
}

func TestNormalizeTypes(t *testing.T) {
	expect := []interface{}{"Zm9v"}
	actual := []interface{}{[]byte("foo")}
	normalizeTypes(actual)
	if !reflect.DeepEqual(expect, actual) {
		t.Error(fmt.Sprintf("\n%v\n%v", expect, actual))
	}
}

type testCase struct {
	Query  string
	Expect []interface{}
}

type testFile struct {
	Test []testCase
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
	return tests.Test
}
