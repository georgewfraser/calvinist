package exec

import (
	"time"
	"unicode"
)

func parseTimestamp(str []rune, timezone *time.Location) (time.Time, error) {
	var year, month, day, hour, minute, second, subsecond int
	var zero time.Time
	mkTime := func() time.Time {
		return time.Date(year, time.Month(month), day, hour, minute, second, subsecond, timezone)
	}
	idx := 0

	// Minimum required length is 8 for a valid timestamp.
	if !CheckRemainingLength(str, idx, 8 /* remaining_length */) ||
		!ParseDigits(str, 4, 5, &idx, &year) ||
		!ParseCharacter(str, '-', &idx) ||
		!ParseDigits(str, 1, 2, &idx, &month) ||
		!ParseCharacter(str, '-', &idx) ||
		!ParseDigits(str, 1, 2, &idx, &day) {
		return zero, invalidTimestamp{}
	}
	if idx >= len(str) {
		return mkTime(), nil // Done consuming <str>.
	}

	// The rest are all optional: time, subseconds, time zone

	// Initial space, 'T', or 't' to kick off the rest.
	if (!ParseCharacter(str, ' ', &idx) && !ParseCharacter(str, 'T', &idx) &&
		!ParseCharacter(str, 't', &idx)) ||
		!CheckRemainingLength(str, idx, 2 /* remaining_length */) {
		return zero, invalidTimestamp{}
	}

	// Time is '[H]H:[M]M:[S]S'.
	if unicode.IsDigit(str[idx]) {
		if !ParsePrefixToTimeParts(str, &idx, &hour, &minute, &second, &subsecond) {
			return zero, invalidTimestamp{}
		}
		if idx >= len(str) {
			return mkTime(), nil // Done consuming <str>.
		}
	} else if str[idx] != '+' && str[idx] != '-' {
		return zero, invalidTimestamp{}
	}
	if len(str[idx:]) == 0 {
		return mkTime(), nil
	}
	switch str[idx] {
	case '+', '-':
		// Canonical time zone form.
		var err error
		timezone, err = MakeTimeZone(str[idx:])
		if err != nil {
			return zero, err
		}
		return mkTime(), nil
	case 'Z', 'z':
		if idx+1 != len(str) {
			// Trailing content after 'Z'.
			return zero, invalidTimestamp{}
		}
		// UTC.
		timezone = time.UTC
		return mkTime(), nil
	default:
		break
	}
	// For a time zone name, it must be a space followed by the name.   Do not
	// allow a space followed by the canonical form (as indicated by a leading
	// '+/-').
	if str[idx] != ' ' || len(str) < idx+2 ||
		str[idx+1] == '+' || str[idx+1] == '-' {
		return zero, invalidTimestamp{}
	}
	idx++
	timezone, err := MakeTimeZone(str[idx:])
	if err != nil {
		return zero, err
	}
	return mkTime(), nil
}

// Returns whether or not there are at least <remaining_length> characters left
// beyond <current_idx> of <str>.
func CheckRemainingLength(str []rune, current_idx, remaining_length int) bool {
	if current_idx+remaining_length > len(str) {
		return false
	}
	return true
}

// Parse between <min_digits> and <max_digits> from <str> starting at
// offset <idx>, incrementing <idx> for parsed digits and returning the
// result in <part_value>.  Returns true if successful, false if not.
func ParseDigits(str []rune, min_digits, max_digits int, idx, part_value *int) bool {
	num_digits := 0
	*part_value = 0
	for num_digits < max_digits && *idx < len(str) && unicode.IsDigit(str[*idx]) {
		*part_value *= 10
		*part_value += int(str[*idx] - '0')
		*idx++
		num_digits++
	}
	if num_digits < min_digits {
		return false
	}
	return true
}

// Parse a single expected character from <str> at offset <idx>, incrementing
// <idx> if successful and return success or failure.
func ParseCharacter(str []rune, character rune,
	idx *int) bool {
	if str[*idx] != character {
		return false
	}
	*idx++
	return true
}

// Parse <str> starting at offset <idx> into <hour>, <minute>, <second> and
// <subsecond> parts, incrementing <idx> for parsed digits. <scale> indicates
// the number of subsecond digits requested. The subsecond part is normalized to
// the requested scale.
// The valid format is [H]H:[M]M:[S]S[.DDDDDDDDD].
// Returns success or failure.
func ParsePrefixToTimeParts(str []rune, idx, hour, minute, second, subsecond *int) bool {
	if !CheckRemainingLength(str, *idx, 5 /* remaining_length */) ||
		!ParseDigits(str, 1, 2, idx, hour) ||
		!CheckRemainingLength(str, *idx, 4 /* remaining_length */) ||
		!ParseCharacter(str, ':', idx) ||
		!ParseDigits(str, 1, 2, idx, minute) ||
		!CheckRemainingLength(str, *idx, 2 /* remaining_length */) ||
		!ParseCharacter(str, ':', idx) ||
		!ParseDigits(str, 1, 2, idx, second) {
		return false
	}
	if *idx >= len(str) {
		return true // Done consuming <str>.
	}

	// Parse the subseconds, if any.
	if str[*idx] == '.' {
		*idx++
		start_subsecond_idx := *idx
		if !ParseDigits(str, 1, 9, idx, subsecond) {
			return false
		}

		// More than 9 subsecond digits doesn't make sense.
		num_parsed_subsecond_digits := *idx - start_subsecond_idx
		if num_parsed_subsecond_digits > 9 {
			return false
		}

		// <scale> is at most 9, and <num_parsed_subsecond_digits> is at least
		// 1, so the difference is no larger than 8 so indexing into
		// powers_of_ten[] cannot read off the end of the array.
		*subsecond *= powers_of_ten[9-num_parsed_subsecond_digits]
	}
	return true
}

var powers_of_ten = [...]int{1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000, 1000000000}

func MakeTimeZone(timezone_string []rune) (*time.Location, error) {
	// An empty time zone is an error.  There is no inherent default.
	if len(timezone_string) == 0 {
		return nil, invalidTimeZone{}
	}

	// First try to parse the time zone as of the canonical form (+HH:MM) since
	// that is not supported by the time library.
	var timezone_sign rune
	var timezone_hour, timezone_minute int
	if ParseTimeZone(timezone_string, &timezone_sign, &timezone_hour, &timezone_minute) {
		var seconds_offset int
		if !TimeZonePartsToOffset(timezone_sign, timezone_hour, timezone_minute, &seconds_offset) {
			return nil, invalidTimeZone{}
		}
		return time.FixedZone("", seconds_offset), nil
	}

	// Otherwise, try to look the time zone up from the Abseil time library.
	// This ultimately looks into the zoneinfo directory (typically
	// /usr/share/zoneinfo, /usr/share/lib/zoneinfo, etc.).
	return time.LoadLocation(string(timezone_string))
}

func ParseTimeZone(timezone_string []rune, timezone_sign *rune, timezone_hour, timezone_minute *int) bool {
	// Check time zone sign.
	if timezone_string[0] != '+' && timezone_string[0] != '-' {
		return false
	}
	*timezone_sign = timezone_string[0]
	*timezone_hour = 0
	*timezone_minute = 0

	idx := 1
	if !CheckRemainingLength(timezone_string, idx, 1 /* remaining_length */) || !ParseDigits(timezone_string, 1, 2, &idx, timezone_hour) {
		return false
	}
	if idx >= len(timezone_string) {
		return true
	}

	if !ParseCharacter(timezone_string, ':', &idx) ||
		!CheckRemainingLength(timezone_string, idx, 1 /* remaining_length */) ||
		!ParseDigits(timezone_string, 1, 2, &idx, timezone_minute) {
		return false
	}
	if idx >= len(timezone_string) {
		return true
	}
	return false
}

// Maps time zone sign, hour, and minute to a total offset in seconds.
// Returns success or failure.
func TimeZonePartsToOffset(timezone_sign rune, timezone_hour, timezone_minute int, timezone_offset *int) bool {
	if !IsValidTimeZoneParts(timezone_sign, timezone_hour, timezone_minute) {
		return false
	}

	*timezone_offset = (timezone_hour*60 + timezone_minute) * 60
	if timezone_sign == '-' {
		*timezone_offset = -*timezone_offset
	}
	return true
}

// This function expects the timezone hour and minute to be positive values,
// with the offset direction determined by <timezone_sign>.
func IsValidTimeZoneParts(timezone_sign rune, timezone_hour, timezone_minute int) bool {
	if timezone_sign != '+' && timezone_sign != '-' {
		return false
	}
	if timezone_hour > 14 || timezone_hour < 0 ||
		timezone_minute > 59 || timezone_minute < 0 {
		return false
	}
	// Since the negative and positive ranges are the same, we don't need
	// to worry about the sign.  This check ensures that we don't allow a
	// timezone like +14:59 that would pass the previous check.
	return IsValidTimeZone(timezone_hour*60 + timezone_minute)
}

func IsValidTimeZone(timezone_minutes_offset int) bool {
	const kTimezoneOffsetMin = -60 * 14
	const kTimezoneOffsetMax = 60 * 14
	return timezone_minutes_offset >= kTimezoneOffsetMin &&
		timezone_minutes_offset <= kTimezoneOffsetMax
}

type invalidTimestamp struct{}

func (invalidTimestamp) Error() string {
	return "invalid timestamp"
}

type invalidTimeZone struct{}

func (invalidTimeZone) Error() string {
	return "invalid time zone"
}

type outOfRange struct{}

func (outOfRange) Error() string {
	return "out of range"
}
