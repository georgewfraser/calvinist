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

func extractDatePart(date time.Time, part int32) int64 {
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
	case WEEK_MONDAY:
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

// If `day` is a `weekday`, return `day`, otherwise return the next `weekday`.
func nextWeekdayOrToday(date time.Time, weekday time.Weekday) time.Time {
	for date.Weekday() != weekday {
		date = time.Date(date.Year(), date.Month(), date.Day()+1, 0, 0, 0, 0, time.UTC)
	}
	return date
}

func extractDate(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
