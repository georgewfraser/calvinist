package exec

import (
	"regexp"
	"strings"
)

func like(test, pattern string) bool {
	// TODO this needs to be done up-front and baked into the program
	re, err := compileLike(pattern)
	if err != nil {
		panic(err)
	}
	loc := re.FindStringIndex(test)
	return loc != nil && loc[0] == 0 && loc[1] == len(test)
}

func compileLike(pattern string) (*regexp.Regexp, error) {
	var rePattern strings.Builder
	rePattern.WriteString("(?s)")
	patternRunes := []rune(pattern)
	for i := 0; i < len(patternRunes); i++ {
		// We scan the pattern and add it to rePattern char by char. This
		// works correctly for multibyte characters in UTF-8 encoded strings.
		// Because all their bytes have value greater than 127, they cannot
		// be equal to any characters special-case below and so they get copied
		// to rePattern verbatim.
		c := patternRunes[i]
		switch c {
		case '\\':
			if i+1 >= len(patternRunes) {
				return nil, badPattern{"LIKE pattern ends with a backslash"}
			}
			i++
			c = patternRunes[i]
			if isRegexSpecialChar(c) {
				rePattern.WriteRune('\\')
			}
			rePattern.WriteRune(c)
			break
		case '_':
			rePattern.WriteRune('.')
			break
		case '%':
			rePattern.WriteString(".*")
			break
		default:
			if isRegexSpecialChar(c) {
				rePattern.WriteRune('\\')
			}
			rePattern.WriteRune(c)
		}
	}

	return regexp.Compile(rePattern.String())
}

type badPattern struct {
	message string
}

func (err badPattern) Error() string { return err.message }

func isRegexSpecialChar(c rune) bool {
	switch c {
	case '\\', '.', '*', '?', '+', '^', '$', '|', '(', ')', '[', ']', '{', '}':
		return true
	default:
		return false
	}
}
