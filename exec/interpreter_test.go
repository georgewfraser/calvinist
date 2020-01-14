package exec

import (
	"context"
	"encoding/base64"
	"math/big"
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

type MockFrame map[Slot]interface{}

func (frame MockFrame) Get(i Slot) interface{} {
	return frame[i]
}
func (frame MockFrame) Set(i Slot, v interface{}) {
	frame[i] = v
}
func (frame MockFrame) IsNull(i Slot) bool {
	return frame[i] == nil
}
func (frame MockFrame) SetNull(i Slot) {
	frame[i] = nil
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
		var req zetasql.AnalyzeRequest
		req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: tt.Query}
		req.Options = zclient.DefaultAnalyzerOptions()
		req.SimpleCatalog = schema
		resp, err := sql.Analyze(context.Background(), &req)
		if err != nil {
			t.Log(tt.Query)
			t.Error(err)
			continue
		}
		statement := resp.GetResolvedStatement()
		query := statement.Node.(*zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode).ResolvedQueryStmtNode
		var optimizer opt.Optimizer
		expr := opt.Convert(statement)
		optimized, _ := optimizer.Optimize(expr, stats)
		interpreter := interpret(optimized)
		frame := make(MockFrame)
		store := make(MockStore, 0)
		var tuple []interface{}
		interpreter.Execute(frame, store, func(frame Frame) {
			tuple = make([]interface{}, len(query.OutputColumnList))
			for i, c := range query.OutputColumnList {
				slot := Slot(*c.Column.ColumnId)
				tuple[i] = frame.Get(slot)
			}
		})
		tuple = normalizeTypes(tuple)
		if !reflect.DeepEqual(tt.Expect, tuple) {
			t.Log(tt.Query)
			t.Error(tuple)
		}
		actual.Test = append(actual.Test, testCase{tt.Query, tuple})
	}
	out, err := os.OpenFile("./interpreter_test.x.toml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	encoder := toml.NewEncoder(out)
	encoder.Indent = ""
	encoder.Encode(actual)
}

func TestNormalizeTypes(t *testing.T) {
	expect := []interface{}{int64(1), float64(1.0), time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), "Zm9v"}
	actual := []interface{}{uint32(1), 1.0, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), []byte("foo")}
	actual = normalizeTypes(actual)
	if !reflect.DeepEqual(expect, actual) {
		t.Error("\n", expect, "\n", actual)
	}
}

func normalizeTypes(tuple []interface{}) []interface{} {
	for i, value := range tuple {
		if value == nil {
			tuple[i] = "<nil>"
		}
		switch value := value.(type) {
		case uint32:
			tuple[i] = int64(value)
		case uint64:
			tuple[i] = int64(value)
		case int32:
			tuple[i] = int64(value)
		case int64:
			tuple[i] = int64(value)
		case float32:
			tuple[i] = float64(value)
		case float64:
			tuple[i] = float64(value)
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
	return tuple
}
