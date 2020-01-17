package exec

import (
	"testing"
	"time"
)

var extractDatePartTests = []struct {
	year   int
	month  time.Month
	day    int
	part   DatePart
	expect int64
}{
	{2020, 1, 1, DAYOFWEEK, 4},
	{2020, 1, 1, DAY, 1},
	{2020, 1, 1, DAYOFYEAR, 1},
	{2020, 1, 1, WEEK, 0},
	{2020, 1, 1, WEEK_MONDAY, 0},
	{2020, 1, 1, WEEK_TUESDAY, 0},
	{2020, 1, 1, WEEK_WEDNESDAY, 1},
	{2020, 1, 1, WEEK_THURSDAY, 0},
	{2020, 1, 1, WEEK_FRIDAY, 0},
	{2020, 1, 1, WEEK_SATURDAY, 0},
	{2020, 1, 1, ISOWEEK, 1},
	{2020, 1, 1, MONTH, 1},
	{2020, 1, 1, QUARTER, 1},
	{2020, 1, 1, YEAR, 2020},
	{2020, 1, 1, ISOYEAR, 2020},

	{2019, 12, 31, DAYOFWEEK, 3},
	{2019, 12, 31, DAY, 31},
	{2019, 12, 31, DAYOFYEAR, 365},
	{2019, 12, 31, WEEK, 52},
	{2019, 12, 31, WEEK_MONDAY, 52},
	{2019, 12, 31, WEEK_TUESDAY, 53},
	{2019, 12, 31, WEEK_WEDNESDAY, 52},
	{2019, 12, 31, WEEK_THURSDAY, 52},
	{2019, 12, 31, WEEK_FRIDAY, 52},
	{2019, 12, 31, WEEK_SATURDAY, 52},
	{2019, 12, 31, ISOWEEK, 1},
	{2019, 12, 31, MONTH, 12},
	{2019, 12, 31, QUARTER, 4},
	{2019, 12, 31, YEAR, 2019},
	{2019, 12, 31, ISOYEAR, 2020},
}

func TestExtractDatePart(t *testing.T) {
	for _, tt := range extractDatePartTests {
		date := time.Date(tt.year, tt.month, tt.day, 0, 0, 0, 0, time.UTC)
		actual := extractTimestampPart(date, int32(tt.part))
		if tt.expect != actual {
			t.Error(date, tt.part, tt.expect, actual)
		}
	}
}

var dateDiffTests = []struct {
	leftYear   int
	leftMonth  time.Month
	leftDay    int
	rightYear  int
	rightMonth time.Month
	rightDay   int
	part       DatePart
	expect     int64
}{
	{2020, 01, 01, 2001, 01, 01, YEAR, 19},
	{2020, 01, 01, 2001, 01, 01, MONTH, 228},
	{2020, 01, 01, 2001, 01, 01, DAY, 6939},
	{2020, 01, 01, 2001, 01, 01, QUARTER, 76},
	{2020, 01, 01, 2001, 01, 01, WEEK, 991},
	{2020, 01, 01, 2001, 01, 01, ISOYEAR, 19},
	{2020, 01, 01, 2001, 01, 01, ISOWEEK, 991},
	{2020, 01, 01, 2001, 01, 01, WEEK_MONDAY, 991},
	{2020, 01, 01, 2001, 01, 01, WEEK_TUESDAY, 992},
	{2020, 01, 01, 2001, 01, 01, WEEK_WEDNESDAY, 992},
	{2020, 01, 01, 2001, 01, 01, WEEK_THURSDAY, 991},
	{2020, 01, 01, 2001, 01, 01, WEEK_FRIDAY, 991},
	{2020, 01, 01, 2001, 01, 01, WEEK_SATURDAY, 991},
}

func TestDateDiff(t *testing.T) {
	for _, tt := range dateDiffTests {
		left := time.Date(tt.leftYear, tt.leftMonth, tt.leftDay, 0, 0, 0, 0, time.UTC)
		right := time.Date(tt.rightYear, tt.rightMonth, tt.rightDay, 0, 0, 0, 0, time.UTC)
		actual := timestampDiff(left, right, int32(tt.part))
		if actual != tt.expect {
			t.Error(tt.part, tt.expect, actual)
		}
	}
}
