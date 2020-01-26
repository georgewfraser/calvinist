package exec

import (
	"io/ioutil"
	"math/rand"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func TestLoadDB(t *testing.T) {
	store := store.Mock()
	runFile("../testdb/employees.sql", store)
	runFile("../testdb/load_departments.dump", store)
	runFile("../testdb/load_dept_emp.dump", store)
}

func runFile(relative string, store store.Interface) {
	cat := meta.New(store)
	file, err := ioutil.ReadFile(relative)
	if err != nil {
		panic(err)
	}
	sql := string(file)
	offset := int32(0)
	for offset < int32(len(sql)) {
		// Analyze the next statement
		var stmt *zetasql.AnyResolvedStatementProto
		stmt, offset, err = zclient.Analyze(sql, offset, cat.SimpleCatalog())
		if err != nil {
			panic(err)
		}
		// Optimize and execute
		optimized, _ := opt.Optimize(opt.Convert(stmt), cat)
		interpreter, types := interpret(optimized, cat)
		slots := make([]interface{}, len(types))
		now := time.Date(2020, 1, 1, 2, 3, 4, 0, time.UTC)
		seed := rand.New(rand.NewSource(0))
		frame := mockFrame{now, seed, slots, types}
		interpreter.Execute(frame, store, func(frame Frame) {
			// Nothing to do, we are executing for side-effects on store
		})
	}
}
