package exec

import (
	"io/ioutil"

	"github.com/BurntSushi/toml"
)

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
