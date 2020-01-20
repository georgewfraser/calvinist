package exec

import (
	"context"
	"io/ioutil"
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
	"github.com/golang/protobuf/proto"
)

func TestLoadDB(t *testing.T) {
	file, err := ioutil.ReadFile("../testdb/employees.sql")
	if err != nil {
		panic(err)
	}
	contents := string(file)
	sql := zclient.MockZetaSql()
	since := int32(0)
	for since < int32(len(contents)) {
		// Figure out the boundaries of the next statement
		until, err := nextStatement(sql, contents, since)
		if err != nil {
			println(err.Error())
		}
		// Analyze the next statement
		analyze, err := analyzeStatement(sql, contents[since:until])
		if err != nil {
			println(err.Error())
		}
		println(proto.MarshalTextString(analyze))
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

func analyzeStatement(sql zetasql.ZetaSqlLocalServiceClient, stmt string) (*zetasql.AnalyzeResponse, error) {
	var req zetasql.AnalyzeRequest
	req.Target = &zetasql.AnalyzeRequest_SqlStatement{SqlStatement: stmt}
	req.Options = zclient.DefaultAnalyzerOptions()
	return sql.Analyze(context.Background(), &req)
}
