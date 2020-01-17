package exec

import "time"

type DatePart int32

const (
	YEAR        = 1  // 0 - 10000
	MONTH       = 2  // 1 - 12
	DAY         = 3  // 1 - 31
	DAYOFWEEK   = 4  // 1=Sunday ... 7=Saturday
	DAYOFYEAR   = 5  // 1 - 366
	QUARTER     = 6  // 1 - 4
	HOUR        = 7  // 0 - 23
	MINUTE      = 8  // 0 - 59
	SECOND      = 9  // 0 - 59
	MILLISECOND = 10 // 0 - 999
	MICROSECOND = 11 // 0 - 999999
	NANOSECOND  = 12 // 0 - 999999999
	DATE        = 13 // -106650=kDateMin - 106650=kDateMax
	WEEK        = 14 // 0 - 53
	DATETIME    = 15 // [0001-01-01 00:00:00, 10000-01-01 00:00:00)
	TIME        = 16 // [00:00:00, 24:00:00)
	ISOYEAR     = 17 // 0 - 9999
	ISOWEEK     = 18 // 1 - 53

	// WEEK(SUNDAY) is omitted because it is the same as WEEK.
	WEEK_MONDAY    = 19
	WEEK_TUESDAY   = 20
	WEEK_WEDNESDAY = 21
	WEEK_THURSDAY  = 22
	WEEK_FRIDAY    = 23
	WEEK_SATURDAY  = 24
)

func extractTimestampPart(date time.Time, part int32) int64 {
	switch DatePart(part) {
	case HOUR:
		return int64(date.Hour())
	case MINUTE:
		return int64(date.Minute())
	case SECOND:
		return int64(date.Second())
	case MILLISECOND:
		return int64(date.Nanosecond() / 1000 / 1000)
	case MICROSECOND:
		return int64(date.Nanosecond() / 1000)
	case NANOSECOND:
		return int64(date.Nanosecond())
	case DAYOFWEEK:
		return int64(date.Weekday()) + 1
	case DAY:
		return int64(date.Day())
	case DAYOFYEAR:
		return int64(date.YearDay())
	case WEEK,
		WEEK_MONDAY,
		WEEK_TUESDAY,
		WEEK_WEDNESDAY,
		WEEK_THURSDAY,
		WEEK_FRIDAY,
		WEEK_SATURDAY:
		firstCalendarDayOfYear := time.Date(date.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		weekday := getFirstWeekDayOfWeek(DatePart(part))
		effectiveFirstDayOfYear := nextWeekdayOrToday(firstCalendarDayOfYear, weekday)
		if date.Before(effectiveFirstDayOfYear) {
			return 0
		}
		return int64(date.YearDay()-effectiveFirstDayOfYear.YearDay())/7 + 1
	case ISOWEEK:
		_, week := date.ISOWeek()
		return int64(week)
	case MONTH:
		return int64(date.Month())
	case QUARTER:
		return int64((date.Month()-1)/3) + 1
	case YEAR:
		return int64(date.Year())
	case ISOYEAR:
		year, _ := date.ISOWeek()
		return int64(year)
	default:
		panic(part)
	}
}

func getFirstWeekDayOfWeek(part DatePart) time.Weekday {
	switch part {
	case WEEK:
		return time.Sunday
	case WEEK_MONDAY, ISOWEEK:
		return time.Monday
	case WEEK_TUESDAY:
		return time.Tuesday
	case WEEK_WEDNESDAY:
		return time.Wednesday
	case WEEK_THURSDAY:
		return time.Thursday
	case WEEK_FRIDAY:
		return time.Friday
	case WEEK_SATURDAY:
		return time.Saturday
	default:
		panic(part)
	}
}

func getFirstDayOfIsoYear(day time.Time) time.Time {
	isoYear := getIsoYear(day)
	// Find the first Thursday.
	firstDay := time.Date(isoYear, 1, 1, 0, 0, 0, 0, time.UTC)
	firstThursday := nextWeekdayOrToday(firstDay, time.Thursday)
	// The first day of the iso year is the prior monday.
	return prevWeekday(firstThursday, time.Monday)
}

func getIsoYear(day time.Time) int {
	// ISO year numbers diverge from Gregorian calendar year numbers at the
	// beginnings and ends of some years. Specifically, if this date is at
	// least 12/29 and the week that the date falls in has four or more days
	// in the following year, then the ISO year is that of the following
	// year. A similar principal applies for dates between 1/1 and 1/3.
	mondayOfWeek := prevWeekdayOrToday(day, time.Monday)
	dayDefiningYearOfWeek := nextWeekday(mondayOfWeek, time.Thursday)
	return dayDefiningYearOfWeek.Year()
}

func nextWeekday(t time.Time, weekday time.Weekday) time.Time {
	t = t.AddDate(0, 0, 1)
	for t.Weekday() != weekday {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func prevWeekday(t time.Time, weekday time.Weekday) time.Time {
	t = t.AddDate(0, 0, -1)
	for t.Weekday() != weekday {
		t = t.AddDate(0, 0, -1)
	}
	return t
}

// If `day` is a `weekday`, return `day`, otherwise return the next `weekday`.
func nextWeekdayOrToday(t time.Time, weekday time.Weekday) time.Time {
	for t.Weekday() != weekday {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// If `day` is a `weekday`, return `day`, otherwise return the previous `weekday`.
func prevWeekdayOrToday(t time.Time, weekday time.Weekday) time.Time {
	for t.Weekday() != weekday {
		t = t.AddDate(0, 0, -1)
	}
	return t
}

func extractDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func timestampTrunc(t time.Time, part int32) time.Time {
	switch DatePart(part) {
	case MICROSECOND:
		return t.Truncate(time.Microsecond)
	case MILLISECOND:
		return t.Truncate(time.Millisecond)
	case SECOND:
		return t.Truncate(time.Second)
	case MINUTE:
		return t.Truncate(time.Minute)
	case HOUR:
		return t.Truncate(time.Hour)
	case DAY:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	case WEEK, WEEK_MONDAY, WEEK_TUESDAY, WEEK_WEDNESDAY, WEEK_THURSDAY, WEEK_FRIDAY, WEEK_SATURDAY, ISOWEEK:
		t := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		firstDayOfWeek := getFirstWeekDayOfWeek(DatePart(part))
		return prevWeekdayOrToday(t, firstDayOfWeek)
	case MONTH:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	case QUARTER:
		return time.Date(t.Year(), (t.Month()-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
	case YEAR:
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	case ISOYEAR:
		return getFirstDayOfIsoYear(t)
	default:
		panic(part)
	}
}

func timestampAdd(t time.Time, amount int64, part int32) time.Time {
	switch DatePart(part) {
	case DAY:
		return t.AddDate(0, 0, int(amount))
	case WEEK:
		return t.AddDate(0, 0, 7*int(amount))
	case MONTH:
		return t.AddDate(0, int(amount), 0)
	case QUARTER:
		return t.AddDate(0, 3*int(amount), 0)
	case YEAR:
		return t.AddDate(int(amount), 0, 0)
	case MICROSECOND:
		return t.Add(time.Duration(amount) * time.Microsecond)
	case MILLISECOND:
		return t.Add(time.Duration(amount) * time.Millisecond)
	case SECOND:
		return t.Add(time.Duration(amount) * time.Second)
	case MINUTE:
		return t.Add(time.Duration(amount) * time.Minute)
	case HOUR:
		return t.Add(time.Duration(amount) * time.Hour)
	default:
		panic(part)
	}
}

func timestampDiff(later, earlier time.Time, part int32) int64 {
	switch DatePart(part) {
	case YEAR:
		return int64(later.Year() - earlier.Year())
	case MONTH:
		return int64(12*(later.Year()-earlier.Year()) + int(later.Month()-earlier.Month()))
	case DAY:
		later, earlier := timestampTrunc(later, part), timestampTrunc(earlier, part)
		millis := later.Sub(earlier).Milliseconds()
		return millis / 86400000
	case QUARTER:
		return int64(4*(later.Year()-earlier.Year()) + int(later.Month()-earlier.Month())/3)
	case ISOYEAR:
		laterYear, _ := later.ISOWeek()
		earlierYear, _ := earlier.ISOWeek()
		return int64(laterYear - earlierYear)
	case WEEK, WEEK_MONDAY, WEEK_TUESDAY, WEEK_WEDNESDAY, WEEK_THURSDAY, WEEK_FRIDAY, WEEK_SATURDAY, ISOWEEK:
		later, earlier := timestampTrunc(later, part), timestampTrunc(earlier, part)
		millis := later.Sub(earlier).Milliseconds()
		return millis / 86400000 / 7
	case HOUR:
		return int64(later.Sub(earlier).Hours())
	case MINUTE:
		return int64(later.Sub(earlier).Minutes())
	case SECOND:
		return int64(later.Sub(earlier).Seconds())
	case MILLISECOND:
		return later.Sub(earlier).Milliseconds()
	case MICROSECOND:
		return later.Sub(earlier).Microseconds()
	default:
		panic(part)
	}
}
