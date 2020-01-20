package exec

import (
	"regexp"
)

func substr2(value string, position int64) string {
	runes := []rune(value)
	if position > int64(len(runes)) {
		return ""
	}
	if position < 0 {
		position = int64(len(runes)) + position + 1
	}
	if position <= 0 {
		position = 1
	}
	return string(runes[position-1:])
}

func substr3(value string, position, length int64) string {
	runes := []rune(value)
	if position > int64(len(runes)) {
		return ""
	}
	if position < 0 {
		position = int64(len(runes)) + position + 1
	}
	if position <= 0 {
		position = 1
	}
	if length > int64(len(runes))-position+1 {
		length = int64(len(runes)) - position + 1
	}
	return string(runes[position-1 : position-1+length])
}

func regexpExtract(value, pattern string) (match string, isNull bool) {
	re := regexp.MustCompile(pattern)
	if re.NumSubexp() > 0 {
		loc := re.FindStringSubmatchIndex(value)
		if loc == nil {
			return "", true
		}
		from, until := loc[2], loc[3]
		if from == -1 {
			return "", true
		}
		return value[from:until], false
	}
	loc := re.FindStringIndex(value)
	if loc == nil {
		return "", true
	}
	from, until := loc[0], loc[1]
	if from == -1 {
		return "", true
	}
	return value[from:until], false
}

func regexpExtractAll(value, pattern string) []string {
	re := regexp.MustCompile(pattern)
	if re.NumSubexp() > 0 {
		ss := make([]string, 0)
		locs := re.FindAllStringSubmatchIndex(value, -1)
		for _, loc := range locs {
			from, until := loc[2], loc[3]
			if from != -1 {
				ss = append(ss, value[from:until])
			}
		}
		return ss
	}
	ss := make([]string, 0)
	locs := re.FindAllStringIndex(value, -1)
	for _, loc := range locs {
		from, until := loc[0], loc[1]
		if from != -1 {
			ss = append(ss, value[from:until])
		}
	}
	return ss
}

// NOTE: this differs slightly from the ZetaSQL spec.
// We use $1 instead of \1 to represent capture groups.
func regexpReplace(value, pattern, replacement string) string {
	re := regexp.MustCompile(pattern)
	return re.ReplaceAllString(value, replacement)
}

func leftPad(value string, length int64, pattern string) string {
	if length < 0 {
		panic("LPAD length cannot be negative")
	}
	if len(pattern) == 0 {
		panic("LPAD pattern cannot be empty")
	}
	valueRunes, patternRunes := []rune(value), []rune(pattern)
	if int(length) <= len(valueRunes) {
		return string(valueRunes[:length])
	}
	padRunes := make([]rune, int(length)-len(valueRunes))
	for i := 0; i < len(padRunes); i++ {
		padRunes[i] = patternRunes[i%len(patternRunes)]
	}
	return string(padRunes) + string(valueRunes)
}

func rightPad(value string, length int64, pattern string) string {
	if length < 0 {
		panic("LPAD length cannot be negative")
	}
	if len(pattern) == 0 {
		panic("LPAD pattern cannot be empty")
	}
	valueRunes, patternRunes := []rune(value), []rune(pattern)
	if int(length) <= len(valueRunes) {
		return string(valueRunes[:length])
	}
	padRunes := make([]rune, int(length)-len(valueRunes))
	for i := 0; i < len(padRunes); i++ {
		padRunes[i] = patternRunes[i%len(patternRunes)]
	}
	return string(valueRunes) + string(padRunes)
}

func reverse(value string) string {
	runes := []rune(value)
	reverse := make([]rune, len(runes))
	for i, r := range runes {
		reverse[len(reverse)-i-1] = r
	}
	return string(reverse)
}
