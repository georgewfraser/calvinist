package exec

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func TestDML(t *testing.T) {
	var actual testFile
	store := employeesDB()
	cat := meta.AdventureWorks(store)
	for _, tt := range parseTestCases("./dml_test.toml") {
		stmt, _, err := zclient.Analyze(tt.Query, 0, cat.SimpleCatalog())
		if err != nil {
			t.Error(err)
			continue
		}
		optimized, _ := opt.Optimize(opt.Convert(stmt), cat)
		interpreter, types := interpret(optimized, cat)
		slots := make([]interface{}, len(types))
		now := time.Date(2020, 1, 1, 2, 3, 4, 0, time.UTC)
		seed := rand.New(rand.NewSource(0))
		frame := mockFrame{now, seed, slots, types}
		switch node := stmt.Node.(type) {
		case *zetasql.AnyResolvedStatementProto_ResolvedQueryStmtNode:
			output := node.ResolvedQueryStmtNode.OutputColumnList
			var tuple []interface{}
			interpreter.Execute(frame, store, func(frame Frame) {
				tuple = make([]interface{}, len(output))
				for i, c := range output {
					slot := Slot(*c.Column.ColumnId)
					tuple[i] = frame.Get(slot)
				}
			})
			normalizeTypes(tuple)
			validateTuple(tuple)
			normalizeExpect(tt.Expect)
			if !reflect.DeepEqual(tt.Expect, tuple) {
				t.Log(tt.Query)
				t.Error(fmt.Sprintf("\n%s\n%s", formatArray(tt.Expect), formatArray(tuple)))
			}
			actual.Test = append(actual.Test, testCase{tt.Query, tuple})
		default:
			interpreter.Execute(frame, store, func(frame Frame) {})
			actual.Test = append(actual.Test, testCase{tt.Query, nil})
		}
	}
	writeActual(actual, "./dml_test.x.toml")
}
