package exec

import (
	"testing"
	"time"
)

func TestTimestamp(t *testing.T) {

	// The valid timestamp range for timestamps is:
	//   [ 0001-01-01 00:00:00 UTC, 9999-12-31 23:59:59.999999 UTC ]
	var kTimestampMin int64 = -62135596800 * 1000000
	var kTimestampMax int64 = 253402300800*1000000 - 1

	TimestampFromUnixMicros := func(micros int64) time.Time {
		return time.Unix(micros/1000000, (micros%1000000)*1000).UTC()
	}

	var testCases = []struct {
		literal string
		zone    *time.Location
		expect  time.Time
		err     error
	}{
		// {"1970-01-01 00:00:00", time.UTC, TimestampFromUnixMicros(0), nil},
		{"1970-01-01 00:00:00+00", nil, TimestampFromUnixMicros(0), nil},
		{"1970-01-01 00:00:00.000001+00", nil, TimestampFromUnixMicros(1), nil},
		{"1969-12-31 23:59:59.999999+00", nil, TimestampFromUnixMicros(-1), nil},
		{"0001-01-01 00:00:00+00", nil, TimestampFromUnixMicros(kTimestampMin), nil},
		{"9999-12-31 23:59:59.999999+00", nil, TimestampFromUnixMicros(kTimestampMax), nil},
	}
	for _, tt := range testCases {
		actual, err := parseTimestamp([]rune(tt.literal), tt.zone)
		if tt.err != nil {
			if err == nil {
				t.Error(tt.literal, tt.zone, tt.err.Error(), "!=", actual.UTC())
			} else if err.Error() != tt.err.Error() {
				t.Error(tt.literal, tt.zone, tt.err.Error(), "!=", err.Error())
			}
		} else {
			if err != nil {
				t.Error(tt.literal, tt.zone, tt.expect, "!=", err.Error())
			}
			if !tt.expect.Equal(actual.UTC()) {
				t.Error(tt.literal, tt.zone, tt.expect, "!=", actual)
			}
		}
	}
}
