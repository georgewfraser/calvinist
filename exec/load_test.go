package exec

import (
	"fmt"
	"io"
	"io/ioutil"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/stats"
	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func createEmployeesDB(dir string) {
	store := store.Open(dir)
	cat := meta.New(store)
	files := []string{
		"../testdb/employees.sql",
		"../testdb/load_departments.dump",
		"../testdb/load_dept_emp.dump",
		"../testdb/load_dept_manager.dump",
		"../testdb/load_employees.dump",
		"../testdb/load_salaries1.dump",
		"../testdb/load_titles.dump",
	}
	for _, relative := range files {
		file, err := ioutil.ReadFile(relative)
		if err != nil {
			panic(err)
		}
		sql := string(file)
		offset := int32(0)
		for offset < int32(len(sql)) {
			println(fmt.Sprintf("%s:%d", relative, offset))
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
	for _, db := range cat.Databases() {
		for _, table := range cat.Tables(db) {
			stats.Update(store, table)
		}
	}
	store.Flush()
	store.Close()
}

func copyEmployeesDB(dir string) {
	master := "../testdb/.master"
	// os.RemoveAll(master)
	if _, err := os.Stat(master); os.IsNotExist(err) {
		createEmployeesDB(master)
	}
	os.RemoveAll(dir)
	os.Mkdir(dir, os.ModePerm)
	files, _ := ioutil.ReadDir(master)
	for _, file := range files {
		sourceFile := filepath.Join(master, file.Name())
		destFile := filepath.Join(dir, file.Name())
		sourceReader, err := os.Open(sourceFile)
		if err != nil {
			panic(err)
		}
		defer sourceReader.Close()
		destWriter, err := os.Create(destFile)
		if err != nil {
			panic(err)
		}
		defer destWriter.Close()
		io.Copy(destWriter, sourceReader)
	}
}

func employeesDB() store.Interface {
	dir := "../testdb/.copy"
	copyEmployeesDB(dir)
	return store.Open(dir)
}

func TestTestDB(t *testing.T) {
	store := employeesDB()
	defer store.Close()
	cat := meta.New(store)
	stmt, _, err := zclient.Analyze(`select * from test.departments`, 0, cat.SimpleCatalog())
	if err != nil {
		t.Error(err)
		return
	}
	optimized, _ := opt.Optimize(opt.Convert(stmt), cat)
	interpreter, types := interpret(optimized, cat)
	slots := make([]interface{}, len(types))
	now := time.Date(2020, 1, 1, 2, 3, 4, 0, time.UTC)
	seed := rand.New(rand.NewSource(0))
	frame := mockFrame{now, seed, slots, types}
	interpreter.Execute(frame, store, func(frame Frame) {
		println(frame.String())
	})
}
