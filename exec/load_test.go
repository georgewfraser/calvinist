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
)

func TestLoadDB(t *testing.T) {
	store := store.Mock()
	runFile("../testdb/employees.sql", store)
	runFile("../testdb/load_departments.dump", store)
}

func runFile(relative string, store store.Interface) {
	cat := meta.New(store)
	file, err := ioutil.ReadFile(relative)
	if err != nil {
		panic(err)
	}
	sqlScript := string(file)
	stmts, err := zclient.Split(sqlScript)
	if err != nil {
		panic(err)
	}
	for _, sql := range stmts {
		// Analyze the next statement
		stmt, err := zclient.Analyze(sql, cat.SimpleCatalog())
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
