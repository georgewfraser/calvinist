package exec

import "testing"

var likeTests = []struct {
	pattern, test string
	match         bool
}{
	// '_' matches single character...
	{"_", "", false},
	{"_", "a", true},
	{"_", "ab", false},
	// ... any Unicode character actually.
	{"_", "ф", true},

	// Escaped '_' matches itself
	{"\\_", "_", true},
	{"\\_", "a", false},

	// '_' matches CR and LF
	{"_", "\n", true},
	{"_", "\r", true},

	// Now the std::string itself is not valid UTF-8. Should fail in TYPE_STRING mode.
	// {"_", "\xC2", false}, TODO this doesn't match the spec

	// Special regexp characters should be properly escaped.

	// Escaped character in the pattern should be unescaped.

	// '%' should match any std::string
	{"%", "", true},
	{"%", "abc", true},
	{"%", "фюы", true},
	{"% matches LF, CR, and %", "\r\n matches LF, CR, and \t\r\n\b anything", true},

	// A few more more complex expressions
	{"a(%)b", "a()b", true},
	{"a(%)b", "a(z)b", true},
	{"a(_%)b", "a()b", false},
	{"a(_%)b", "a(z)b", true},
	{"a(_\\%)b", "a(z)b", false},
	{"\\a\\(_%\\)\\b", "a(z)b", true},
	{"a%b%c", "abc", true},
	{"a%b%c", "axyzbxyzc", true},
	{"a%xyz%c", "abxybyzbc", false},
	{"a%xyz%c", "abxybyzbxyzbc", true},
}

func TestLike(t *testing.T) {
	for _, tt := range likeTests {
		if like(tt.test, tt.pattern) != tt.match {
			t.Error(tt.pattern, tt.test)
			continue
		}
	}
}
