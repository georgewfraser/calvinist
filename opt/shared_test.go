package opt

import (
	"io/ioutil"
	"strings"

	"github.com/BurntSushi/toml"
)

type testCase struct {
	Query, Expect string
}

type testFile struct {
	Test []testCase
}

func (t testCase) String() string {
	var s strings.Builder
	s.WriteString("[[Test]]\n")
	t.Query = strings.TrimSpace(t.Query)
	if strings.ContainsRune(t.Query, '\n') {
		// query = '''
		s.WriteString("Query = '''\n")
		s.WriteString(t.Query)
		s.WriteString("\n'''\n")
	} else {
		// query = '_'
		s.WriteString("Query = '")
		s.WriteString(t.Query)
		s.WriteString("'\n")
	}
	// expect = '''
	t.Expect = strings.TrimSpace(t.Expect)
	s.WriteString("Expect = '''\n")
	s.WriteString(t.Expect)
	s.WriteString("\n'''\n")
	return s.String()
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
	for _, t := range tests.Test {
		t.Expect = strings.TrimSpace(t.Expect)
	}
	return tests.Test
}
