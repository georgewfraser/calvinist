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

const sampleExtractQuery = `
select extract(DAYOFWEEK from date '2019-12-31')
, extract(DAY from date '2019-12-31')
, extract(DAYOFYEAR from date '2019-12-31')
, extract(WEEK from date '2019-12-31')
, extract(WEEK(MONDAY) from date '2019-12-31')
, extract(WEEK(TUESDAY) from date '2019-12-31')
, extract(WEEK(WEDNESDAY) from date '2019-12-31')
, extract(WEEK(THURSDAY) from date '2019-12-31')
, extract(WEEK(FRIDAY) from date '2019-12-31')
, extract(WEEK(SATURDAY) from date '2019-12-31')
, extract(ISOWEEK from date '2019-12-31')
, extract(MONTH from date '2019-12-31')
, extract(QUARTER from date '2019-12-31')
, extract(YEAR from date '2019-12-31')
, extract(ISOYEAR from date '2019-12-31')
`

func TestExtractDatePart(t *testing.T) {
	for _, tt := range extractDatePartTests {
		date := time.Date(tt.year, tt.month, tt.day, 0, 0, 0, 0, time.UTC)
		actual := extractDatePart(date, int32(tt.part))
		if tt.expect != actual {
			t.Error(date, tt.part, tt.expect, actual)
		}
	}
}
