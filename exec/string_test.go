package exec

import (
	"math"
	"reflect"
	"testing"
)

var substrOneArgTests = []struct {
	test     string
	position int64
	expect   string
}{
	{"", 0, ""},
	{"", 1, ""},
	{"", -1, ""},
	{"abc", 1, "abc"},
	{"abc", 3, "c"},
	{"abc", 4, ""},
	{"abc", 0, "abc"},
	{"abc", -2, "bc"},
	{"abc", -5, "abc"},
	{"abc", math.MinInt64, "abc"},
	{"abc", math.MaxInt64, ""},
	{"ЩФБШ", 0, "ЩФБШ"},
	{"ЩФБШ", 1, "ЩФБШ"},
	{"ЩФБШ", 3, "БШ"},
	{"ЩФБШ", 5, ""},
	{"ЩФБШ", -2, "БШ"},
	{"ЩФБШ", -4, "ЩФБШ"},
	{"ЩФБШ", -5, "ЩФБШ"},
	{"ЩФБШ", math.MinInt64, "ЩФБШ"},
	{"ЩФБШ", math.MaxInt64, ""},
}

func TestSubstring2(t *testing.T) {
	for _, tt := range substrOneArgTests {
		actual := substr2(tt.test, tt.position)
		if tt.expect != actual {
			t.Error(tt.test, tt.position, tt.expect, actual)
		}
	}
}

var substrTwoArgTests = []struct {
	test             string
	position, length int64
	expect           string
}{
	{"", 0, 1, ""},
	{"", 0, 0, ""},
	{"", 1, 1, ""},
	{"", 1, 0, ""},
	{"", -1, 1, ""},
	{"", -1, 0, ""},
	{"abc", 0, 0, ""},
	{"abc", 0, 1, "a"},
	{"abc", -1, 0, ""},
	{"abc", -1, 1, "c"},
	{"abc", 1, 2, "ab"},
	{"abc", 3, 1, "c"},
	{"abc", 3, 0, ""},
	{"abc", 2, 1, "b"},
	{"abc", 4, 5, ""},
	{"abc", 1, math.MaxInt64, "abc"},
	{"abc", -2, 1, "b"},
	{"abc", -5, 2, "ab"},
	{"abc", -5, 0, ""},
	{"abc", math.MinInt64, 1, "a"},
	{"abc", math.MaxInt64, math.MaxInt64, ""},
	{"ЩФБШ", 0, 2, "ЩФ"},
	{"ЩФБШ", 0, 5, "ЩФБШ"},
	{"ЩФБШ", 2, 1, "Ф"},
	{"ЩФБШ", 2, 5, "ФБШ"},
	{"ЩФБШ", 3, 2, "БШ"},
	{"ЩФБШ", 5, 2, ""},
	{"ЩФБШ", -2, 3, "БШ"},
	{"ЩФБШ", -2, 1, "Б"},
	{"ЩФБШ", -4, 5, "ЩФБШ"},
	{"ЩФБШ", -3, 2, "ФБ"},
	{"ЩФБШ", -5, 3, "ЩФБ"},
	{"ЩФБШ", math.MinInt64, 1, "Щ"},
	{"ЩФБШ", math.MaxInt64, 1, ""},
}

func TestSubstring3(t *testing.T) {
	for _, tt := range substrTwoArgTests {
		actual := substr3(tt.test, tt.position, tt.length)
		if tt.expect != actual {
			t.Error(tt.test, tt.position, tt.length, tt.expect, actual)
		}
	}
}

var regexpExtractTests = []struct {
	value, pattern string
	expect         interface{}
}{
	{"", "", ""},
	{"", "abc", nil},
	{"abc", "abc", "abc"},
	{"abc", "^a", "a"},
	{"abc", "^b", nil},
	{"abcdef", "a.c.*f", "abcdef"},
	{"abcdef", "ac.*e.", nil},
	{"abcdef", "bcde", "bcde"},
	{"щцф", ".{3}", "щцф"},
	{"щцф", ".{6}", nil},
	{"", "()", ""},
	{"", "(abc)", nil},
	{"", "(abc)?", nil},
	{"abc", "a(b)c", "b"},
	{"abcdef", "a(.c.*)f", "bcde"},
	{"abcdef", "(bcde)", "bcde"},
	{"щцф", "щ(.).", "ц"},
	{"щцф", "(?:щ|ц)(ц|ф)(?:щ|ф)", "ц"},
	{"щцф", "(.{6})", nil},
}

func TestRegexpExtract(t *testing.T) {
	for _, tt := range regexpExtractTests {
		var actual interface{}
		actual, isNull := regexpExtract(tt.value, tt.pattern)
		if isNull {
			actual = nil
		}
		if !reflect.DeepEqual(tt.expect, actual) {
			t.Error(tt.value, tt.pattern, tt.expect, actual)
		}
	}
}

var regexpExtractAllTests = []struct {
	value, pattern string
	expect         []string
}{
	{"", "", []string{""}},
	{"", "abc", []string{}},
	{"abc", ".", []string{"a", "b", "c"}},
	{"aaa", "^a", []string{"a"}},
	{"abc", "abc", []string{"abc"}},
	{"abcdef", "a.c.*f", []string{"abcdef"}},
	{"abcdef", "ac.*e.", []string{}},
	{"abcdef", "bcde", []string{"bcde"}},
	{"aabca", "a*", []string{"aa", "", "a"}}, // Google reference impl has an extra ""
	{"aaba", "a?", []string{"a", "a", "a"}},  // Google reference impl has a ""
	{"baac", "a*", []string{"", "aa", ""}},
	{"abcd", "a(bc)*", []string{"bc"}},
	{"щцф", ".", []string{"щ", "ц", "ф"}},
	{"щцф", ".{3}", []string{"щцф"}},
	{"щцф", ".{6}", []string{}},
	{"щццф", "ц*", []string{"", "цц", ""}},
	{"", "()", []string{""}},
	{"", "(abc)", []string{}},
	{"", "(abc)?", []string{}}, // Google reference impl has a ""
	{"abc", "a(b)c", []string{"b"}},
	{"abbb", "^a*(b)", []string{"b"}},
	{"XbASDZb", "(.)b", []string{"X", "Z"}},
	{"abcdef", "a(.c.*)f", []string{"bcde"}},
	{"abcdef", "(bcde)", []string{"bcde"}},
	{"this_is__a___Test", "(.*?)(?:_|$)", []string{"this", "is", "", "a", "", "", "Test"}},
	{"щцф", "щ(.).", []string{"ц"}},
	{"щцф", "(.{6})", []string{}},
}

func TestRegexpExtractAll(t *testing.T) {
	for _, tt := range regexpExtractAllTests {
		actual := regexpExtractAll(tt.value, tt.pattern)
		if !reflect.DeepEqual(tt.expect, actual) {
			t.Errorf("%s %s %#v %#v", tt.value, tt.pattern, tt.expect, actual)
		}
	}
}

var leftPadTests = []struct {
	value   string
	length  int64
	padding string
	expect  string
}{
	{"abcdef", 0, "defgh", ""},
	{"abcdef", 6, "defgh", "abcdef"},
	{"abcdef", 4, "defgh", "abcd"},
	{"abcdef", 3, "defgh", "abc"},
	{"abcde", 4, "defgh", "abcd"},
	{"abcde", 3, "defgh", "abc"},
	{"abc", 5, "defgh", "deabc"},
	{"abc", 7, "defg", "defgabc"},
	{"abc", 4, "def", "dabc"},
	{"abc", 10, "defg", "defgdefabc"},
	{"abcx", 5, "defgh", "dabcx"},
	{"abcx", 7, "defg", "defabcx"},
	{"abcx", 10, "defg", "defgdeabcx"},
	{"abc", 7, "-", "----abc"},
	{"", 7, "-", "-------"},
	{"", 7, "def", "defdefd"},
	{"¼¼¼𠈓𠈓𠈓", 6, "智者不終朝", "¼¼¼𠈓𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 5, "智者不終朝", "¼¼¼𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 7, "智者不終朝", "智¼¼¼𠈓𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 10, "智者朝", "智者朝智¼¼¼𠈓𠈓𠈓"},
	{"¼¼𠈓𠈓", 10, "智者朝", "智者朝智者朝¼¼𠈓𠈓"},

	{"¼¼¼𠈓𠈓𠈓", 7, " ", " ¼¼¼𠈓𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 10, " ", "    ¼¼¼𠈓𠈓𠈓"},
	{"", 5, " ", "     "},
}

func TestLeftPad(t *testing.T) {
	for _, tt := range leftPadTests {
		actual := leftPad(tt.value, tt.length, tt.padding)
		if tt.expect != actual {
			t.Error(tt.value, tt.length, tt.padding, tt.expect, actual)
		}
	}
}

var rightPadTests = []struct {
	value   string
	length  int64
	padding string
	expect  string
}{
	{"abcdef", 0, "defgh", ""},
	{"abcdef", 6, "defgh", "abcdef"},
	{"abcdef", 4, "defgh", "abcd"},
	{"abcdef", 3, "defgh", "abc"},
	{"abc", 5, "defgh", "abcde"},
	{"abc", 7, "defg", "abcdefg"},
	{"abc", 4, "def", "abcd"},
	{"abc", 10, "defg", "abcdefgdef"},
	{"abcx", 5, "defgh", "abcxd"},
	{"abcx", 7, "defg", "abcxdef"},
	{"abcx", 8, "def", "abcxdefd"},
	{"abcx", 10, "defg", "abcxdefgde"},
	{"abc", 7, "-", "abc----"},
	{"", 7, "-", "-------"},
	{"", 7, "def", "defdefd"},
	{"¼¼¼𠈓𠈓𠈓", 6, "智者不終朝", "¼¼¼𠈓𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 5, "智者不終朝", "¼¼¼𠈓𠈓"},
	{"¼¼¼𠈓𠈓𠈓", 7, "智者不終朝", "¼¼¼𠈓𠈓𠈓智"},
	{"¼¼¼𠈓𠈓𠈓", 10, "智者朝", "¼¼¼𠈓𠈓𠈓智者朝智"},

	{"¼¼¼𠈓𠈓𠈓", 7, " ", "¼¼¼𠈓𠈓𠈓 "},
	{"¼¼¼𠈓𠈓𠈓", 10, " ", "¼¼¼𠈓𠈓𠈓    "},
	{"", 5, " ", "     "},
}

func TestRightPad(t *testing.T) {
	for _, tt := range rightPadTests {
		actual := rightPad(tt.value, tt.length, tt.padding)
		if tt.expect != actual {
			t.Error(tt.value, tt.length, tt.padding, tt.expect, actual)
		}
	}
}
