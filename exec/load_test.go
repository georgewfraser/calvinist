package exec

import (
	"context"
	"io/ioutil"
	"math/rand"
	"testing"
	"time"

	"github.com/georgewfraser/calvinist/store"
	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
)

func TestLoadDB(t *testing.T) {
	file, err := ioutil.ReadFile("../testdb/employees.sql")
	if err != nil {
		panic(err)
	}
	contents := string(file)
	sql := zclient.MockZetaSql()
	store := store.Mock()
	since := int32(0)
	for since < int32(len(contents)) {
		// Figure out the boundaries of the next statement
		until, err := nextStatement(sql, contents, since)
		if err != nil {
			println(err.Error())
		}
		// Analyze the next statement
		stmt, err := analyzeStatement(sql, contents[since:until])
		if err != nil {
			println(err.Error())
		}
		// Optimize and execute
		optimized := optimizeQuery(store, stmt)
		interpreter := interpret(optimized)
		frame := mockFrame{time.Date(2020, 1, 1, 2, 3, 4, 0, time.UTC), rand.New(rand.NewSource(0)), make(map[Slot]interface{})}
		interpreter.Execute(frame, store, func(frame Frame) {
			// Nothing to do, we are executing for side-effects on store
		})
		// Advance to the next statement
		since = until
	}
}

func nextStatement(sql zetasql.ZetaSqlLocalServiceClient, contents string, since int32) (int32, error) {
	var req zetasql.ExtractTableNamesFromNextStatementRequest
	req.Options = zclient.DefaultLanguageOptions()
	req.ParseResumeLocation = &zetasql.ParseResumeLocationProto{Input: &contents, BytePosition: &since}
	resp, err := sql.ExtractTableNamesFromNextStatement(context.Background(), &req)
	if err != nil {
		return since, err
	}
	until := *resp.ResumeBytePosition
	return until, nil
}

func analyzeStatement(sql zetasql.ZetaSqlLocalServiceClient, stmt string) (*zetasql.AnyResolvedStatementProto, error) {
	var req zetasql.AnalyzeRequest
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: stmt}
	req.Options = zclient.DefaultAnalyzerOptions()
	analyze, err := sql.Analyze(context.Background(), &req)
	if err != nil {
		return nil, err
	}
	return analyze.GetResolvedStatement(), nil
}
