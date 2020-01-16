package main

import "github.com/georgewfraser/calvinist/opt"

type allowCastGroup struct {
	From opt.Type
	To   []allowCast
}

type allowCast struct {
	From, To opt.Type
	Cast     string
}

var allowedCasts = []allowCast{
	allowCast{opt.BOOL, opt.BOOL, ""},
	allowCast{opt.BOOL, opt.INT64, ""},
	allowCast{opt.BOOL, opt.STRING, ""},
	allowCast{opt.INT64, opt.BOOL, ""},
	allowCast{opt.INT64, opt.INT64, ""},
	allowCast{opt.INT64, opt.DOUBLE, ""},
	allowCast{opt.INT64, opt.STRING, ""},
	allowCast{opt.INT64, opt.ENUM, ""},
	allowCast{opt.INT64, opt.NUMERIC, ""},
	allowCast{opt.NUMERIC, opt.INT64, ""},
	allowCast{opt.NUMERIC, opt.DOUBLE, ""},
	allowCast{opt.NUMERIC, opt.NUMERIC, ""},
	allowCast{opt.NUMERIC, opt.STRING, ""},
	allowCast{opt.DOUBLE, opt.INT64, ""},
	allowCast{opt.DOUBLE, opt.DOUBLE, ""},
	allowCast{opt.DOUBLE, opt.STRING, ""},
	allowCast{opt.DOUBLE, opt.NUMERIC, ""},
	allowCast{opt.STRING, opt.INT64, ""},
	allowCast{opt.STRING, opt.DOUBLE, ""},
	allowCast{opt.STRING, opt.STRING, ""},
	allowCast{opt.STRING, opt.BYTES, ""},
	allowCast{opt.STRING, opt.DATE, "parseTime(coerce)"},
	allowCast{opt.STRING, opt.TIMESTAMP, "parseTime(coerce)"},
	allowCast{opt.STRING, opt.TIME, ""},
	allowCast{opt.STRING, opt.DATETIME, ""},
	allowCast{opt.STRING, opt.ENUM, ""},
	allowCast{opt.STRING, opt.PROTO, ""},
	allowCast{opt.STRING, opt.BOOL, ""},
	allowCast{opt.STRING, opt.NUMERIC, ""},
	allowCast{opt.BYTES, opt.BYTES, ""},
	allowCast{opt.BYTES, opt.STRING, "string(coerce)"},
	allowCast{opt.BYTES, opt.PROTO, ""},
	allowCast{opt.DATE, opt.DATE, ""},
	allowCast{opt.DATE, opt.DATETIME, ""},
	allowCast{opt.DATE, opt.TIMESTAMP, "dateToTime(coerce)"},
	allowCast{opt.DATE, opt.STRING, ""},
	allowCast{opt.TIMESTAMP, opt.DATE, "timeToDate(coerce)"},
	allowCast{opt.TIMESTAMP, opt.DATETIME, ""},
	allowCast{opt.TIMESTAMP, opt.TIME, ""},
	allowCast{opt.TIMESTAMP, opt.TIMESTAMP, ""},
	allowCast{opt.TIMESTAMP, opt.STRING, "formatTime(coerce)"},
	allowCast{opt.TIME, opt.TIME, ""},
	allowCast{opt.TIME, opt.STRING, ""},
	allowCast{opt.DATETIME, opt.DATE, ""},
	allowCast{opt.DATETIME, opt.DATETIME, ""},
	allowCast{opt.DATETIME, opt.STRING, ""},
	allowCast{opt.DATETIME, opt.TIME, ""},
	allowCast{opt.DATETIME, opt.TIMESTAMP, ""},
	allowCast{opt.GEOGRAPHY, opt.GEOGRAPHY, ""},
	allowCast{opt.ENUM, opt.STRING, ""},
	allowCast{opt.ENUM, opt.INT64, ""},
	allowCast{opt.PROTO, opt.STRING, ""},
	allowCast{opt.PROTO, opt.BYTES, ""},
	allowCast{opt.ENUM, opt.ENUM, ""},
	allowCast{opt.PROTO, opt.PROTO, ""},
	allowCast{opt.ARRAY, opt.ARRAY, ""},
	allowCast{opt.STRUCT, opt.STRUCT, ""},
}
