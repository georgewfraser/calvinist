package main

type builtInFunction struct {
	name       string
	kind       builtInFunctionKind
	signatures []builtInSignature
}

type builtInSignature struct {
	returns builtInType
	args    []builtInType
}

type builtInFunctionKind int

const (
	scalar builtInFunctionKind = iota
	aggregate
	analytic
)

type builtInType int

const (
	any_type builtInType = iota
	any_type_comparable
	any_type_supports_grouping
	any_type_supports_comparable
	any_type_optional
	any_type_non_null
	any_type_repeated
	array_any
	bool_type
	bool_type_repeated
	byte_type
	bytes_type
	bytes_type_non_null_non_agg
	date_type
	datepart_type
	datetime_type
	diff_type
	double_type
	double_type_between_0_and_1
	float_type
	has_numeric_type
	int32_type
	int64_type
	int64_type_non_null_positive_non_agg
	int64_type_optional_non_null_non_agg
	numeric_type
	string_type
	string_type_non_null_non_agg
	string_type_optional
	time_type
	timestamp_type
	uint32_type
	uint64_type
)

var allBuiltInFunctions = registerFunctions()

func registerFunctions() map[string]builtInFunction {
	all := make(map[string]builtInFunction)
	register := func(f builtInFunction) {
		all[f.name] = f
	}
	register(builtInFunction{"$extract", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{date_type, datepart_type}},
			{int64_type, []builtInType{timestamp_type, datepart_type, string_type_optional}},
			{int64_type, []builtInType{datetime_type, datepart_type}},
			{int64_type, []builtInType{time_type, datepart_type}},
		},
	})
	register(builtInFunction{"$extract_date", scalar,
		[]builtInSignature{
			{date_type, []builtInType{timestamp_type, string_type_optional}},
			{date_type, []builtInType{datetime_type}},
		},
	})
	register(builtInFunction{"$extract_time", scalar,
		[]builtInSignature{
			{time_type, []builtInType{timestamp_type, string_type_optional}},
			{time_type, []builtInType{datetime_type}},
		},
	})
	register(builtInFunction{"$extract_datetime", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{timestamp_type, string_type_optional}},
		},
	})
	register(builtInFunction{"date_from_unix_date", scalar,
		[]builtInSignature{
			{date_type, []builtInType{int64_type}}},
	})
	register(builtInFunction{"date", scalar,
		[]builtInSignature{
			{date_type, []builtInType{timestamp_type, string_type_optional}},
			{date_type, []builtInType{datetime_type}},
			{date_type, []builtInType{int64_type, int64_type, int64_type}}},
	})
	register(builtInFunction{"timestamp_from_unix_seconds", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}},
			{timestamp_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"timestamp_from_unix_millis", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}},
			{timestamp_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"timestamp_from_unix_micros", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}},
			{timestamp_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"timestamp", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{string_type, string_type_optional}},
			{timestamp_type, []builtInType{date_type, string_type_optional}},
			{timestamp_type, []builtInType{datetime_type, string_type_optional}}},
	})
	register(builtInFunction{"timestamp_seconds", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}}},
	})
	register(builtInFunction{"timestamp_millis", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}}},
	})
	register(builtInFunction{"timestamp_micros", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{int64_type}}},
	})
	register(builtInFunction{"unix_date", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{date_type}}},
	})
	register(builtInFunction{"unix_seconds", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"unix_millis", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"unix_micros", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{timestamp_type}}},
	})
	register(builtInFunction{"time", scalar,
		[]builtInSignature{
			{time_type, []builtInType{int64_type, int64_type, int64_type}},
			{time_type, []builtInType{timestamp_type, string_type_optional}},
			{time_type, []builtInType{datetime_type}},
		},
	})
	register(builtInFunction{"datetime", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{int64_type, int64_type, int64_type, int64_type, int64_type, int64_type}},
			{datetime_type, []builtInType{date_type, time_type}},
			{datetime_type, []builtInType{timestamp_type, string_type_optional}},
			{datetime_type, []builtInType{date_type}},
		},
	})
	register(builtInFunction{"current_date", scalar,
		[]builtInSignature{
			{date_type, []builtInType{string_type_optional}},
		},
	})
	register(builtInFunction{"current_timestamp", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{}},
		},
	})
	register(builtInFunction{"current_datetime", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{string_type_optional}},
		},
	})
	register(builtInFunction{"current_time", scalar,
		[]builtInSignature{
			{time_type, []builtInType{string_type_optional}},
		},
	})
	register(builtInFunction{"date_add", scalar,
		[]builtInSignature{
			{date_type, []builtInType{date_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"datetime_add", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{datetime_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"time_add", scalar,
		[]builtInSignature{
			{time_type, []builtInType{time_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"timestamp_add", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{timestamp_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"date_sub", scalar,
		[]builtInSignature{
			{date_type, []builtInType{date_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"datetime_sub", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{datetime_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"time_sub", scalar,
		[]builtInSignature{
			{time_type, []builtInType{time_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"timestamp_sub", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{timestamp_type, int64_type, datepart_type}},
		},
	})
	register(builtInFunction{"date_diff", scalar,
		[]builtInSignature{
			{diff_type, []builtInType{date_type, date_type, datepart_type}},
		},
	})
	register(builtInFunction{"datetime_diff", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{datetime_type, datetime_type, datepart_type}},
		},
	})
	register(builtInFunction{"time_diff", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{time_type, time_type, datepart_type}},
		},
	})
	register(builtInFunction{"timestamp_diff", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{timestamp_type, timestamp_type, datepart_type}},
		},
	})
	register(builtInFunction{"date_trunc", scalar,
		[]builtInSignature{
			{date_type, []builtInType{date_type, datepart_type}},
		},
	})
	register(builtInFunction{"datetime_trunc", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{datetime_type, datepart_type}},
		},
	})
	register(builtInFunction{"time_trunc", scalar,
		[]builtInSignature{
			{time_type, []builtInType{time_type, datepart_type}},
		},
	})
	register(builtInFunction{"timestamp_trunc", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{timestamp_type, datepart_type, string_type_optional}},
		},
	})
	register(builtInFunction{"format_date", scalar,
		[]builtInSignature{
			{string_type, []builtInType{string_type, date_type}}},
	})
	register(builtInFunction{"format_datetime", scalar,
		[]builtInSignature{
			{string_type, []builtInType{string_type, datetime_type}},
		},
	})
	register(builtInFunction{"format_time", scalar,
		[]builtInSignature{
			{string_type, []builtInType{string_type, time_type}},
		},
	})
	register(builtInFunction{"format_timestamp", scalar,
		[]builtInSignature{
			{string_type, []builtInType{string_type, timestamp_type, string_type_optional}}},
	})
	register(builtInFunction{"parse_date", scalar,
		[]builtInSignature{
			{date_type, []builtInType{string_type, string_type}}},
	})
	register(builtInFunction{"parse_datetime", scalar,
		[]builtInSignature{
			{datetime_type, []builtInType{string_type, string_type}},
		},
	})
	register(builtInFunction{"parse_time", scalar,
		[]builtInSignature{
			{time_type, []builtInType{string_type, string_type}},
		},
	})
	register(builtInFunction{"parse_timestamp", scalar,
		[]builtInSignature{
			{timestamp_type, []builtInType{string_type, string_type, string_type_optional}}},
	})
	register(builtInFunction{"$add", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint64_type, []builtInType{uint64_type, uint64_type}},
			{double_type, []builtInType{double_type, double_type}},
			{numeric_type, []builtInType{numeric_type, numeric_type}},
		},
	})
	register(builtInFunction{"$subtract", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{int64_type, int64_type}},
			{int64_type, []builtInType{uint64_type, uint64_type}},
			{numeric_type, []builtInType{numeric_type, numeric_type}},
			{double_type, []builtInType{double_type, double_type}},
		},
	})
	register(builtInFunction{"$divide", scalar,
		[]builtInSignature{
			{double_type, []builtInType{double_type, double_type}},
			{numeric_type, []builtInType{numeric_type, numeric_type}},
		},
	})
	register(builtInFunction{"$multiply", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint64_type, []builtInType{uint64_type, uint64_type}},
			{double_type, []builtInType{double_type, double_type}},
			{numeric_type, []builtInType{numeric_type, numeric_type}},
		},
	})
	register(builtInFunction{"$unary_minus", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{float_type, []builtInType{float_type}},
			{double_type, []builtInType{double_type}},
			{numeric_type, []builtInType{numeric_type}},
		},
	})
	register(builtInFunction{"$bitwise_not", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{uint32_type, []builtInType{uint32_type}},
			{uint64_type, []builtInType{uint64_type}},
			{bytes_type, []builtInType{bytes_type}},
		},
	})
	register(builtInFunction{"$bitwise_or", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type, int32_type}},
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint32_type, []builtInType{uint32_type, uint32_type}},
			{uint64_type, []builtInType{uint64_type, uint64_type}},
			{bytes_type, []builtInType{bytes_type, bytes_type}},
		},
	})
	register(builtInFunction{"$bitwise_xor", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type, int32_type}},
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint32_type, []builtInType{uint32_type, uint32_type}},
			{uint64_type, []builtInType{uint64_type, uint64_type}},
			{bytes_type, []builtInType{bytes_type, bytes_type}},
		},
	})
	register(builtInFunction{"$bitwise_and", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type, int32_type}},
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint32_type, []builtInType{uint32_type, uint32_type}},
			{uint64_type, []builtInType{uint64_type, uint64_type}},
			{bytes_type, []builtInType{bytes_type, bytes_type}},
		},
	})
	register(builtInFunction{"$bitwise_left_shift", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type, int64_type}},
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint32_type, []builtInType{uint32_type, int64_type}},
			{uint64_type, []builtInType{uint64_type, int64_type}},
			{bytes_type, []builtInType{bytes_type, int64_type}},
		},
	})
	register(builtInFunction{"$bitwise_right_shift", scalar,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type, int64_type}},
			{int64_type, []builtInType{int64_type, int64_type}},
			{uint32_type, []builtInType{uint32_type, int64_type}},
			{uint64_type, []builtInType{uint64_type, int64_type}},
			{bytes_type, []builtInType{bytes_type, int64_type}},
		},
	})
	register(builtInFunction{"bit_count", scalar,
		[]builtInSignature{
			{int64_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{int64_type, []builtInType{uint64_type}},
			{int64_type, []builtInType{bytes_type}}},
	})
	register(builtInFunction{"any_value", aggregate,
		[]builtInSignature{
			{any_type, []builtInType{any_type}}},
	})
	register(builtInFunction{"count", aggregate,
		[]builtInSignature{
			{int64_type, []builtInType{any_type}}},
	})
	register(builtInFunction{"$count_star", aggregate,
		[]builtInSignature{
			{int64_type, []builtInType{}},
		},
	})
	register(builtInFunction{"countif", aggregate,
		[]builtInSignature{
			{int64_type, []builtInType{bool_type}}},
	})
	register(builtInFunction{"sum", aggregate,
		[]builtInSignature{
			{int64_type, []builtInType{int64_type}},
			{uint64_type, []builtInType{uint64_type}},
			{double_type, []builtInType{double_type}},
			{numeric_type, []builtInType{numeric_type}}},
	})
	register(builtInFunction{"avg", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{int64_type}},
			{double_type, []builtInType{uint64_type}},
			{double_type, []builtInType{double_type}},
			{numeric_type, []builtInType{numeric_type}}},
	})
	register(builtInFunction{"bit_and", aggregate,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{uint32_type, []builtInType{uint32_type}},
			{uint64_type, []builtInType{uint64_type}}},
	})
	register(builtInFunction{"bit_or", aggregate,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{uint32_type, []builtInType{uint32_type}},
			{uint64_type, []builtInType{uint64_type}}},
	})
	register(builtInFunction{"bit_xor", aggregate,
		[]builtInSignature{
			{int32_type, []builtInType{int32_type}},
			{int64_type, []builtInType{int64_type}},
			{uint32_type, []builtInType{uint32_type}},
			{uint64_type, []builtInType{uint64_type}}},
	})
	register(builtInFunction{"logical_and", aggregate,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type}}},
	})
	register(builtInFunction{"logical_or", aggregate,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type}}},
	})
	register(builtInFunction{"min", aggregate,
		[]builtInSignature{
			{any_type, []builtInType{any_type}},
		},
	})
	register(builtInFunction{"max", aggregate,
		[]builtInSignature{
			{any_type, []builtInType{any_type}},
		},
	})
	register(builtInFunction{"string_agg", aggregate,
		[]builtInSignature{
			{string_type, []builtInType{string_type}},
			{string_type, []builtInType{string_type, string_type_non_null_non_agg}},
			{bytes_type, []builtInType{bytes_type}},
			{bytes_type, []builtInType{bytes_type, bytes_type_non_null_non_agg}}},
	})
	register(builtInFunction{"array_agg", aggregate,
		[]builtInSignature{
			{array_any, []builtInType{any_type}}},
	})
	register(builtInFunction{"array_concat_agg", aggregate,
		[]builtInSignature{
			{array_any, []builtInType{array_any}}},
	})
	register(builtInFunction{"approx_count_distinct", aggregate,
		[]builtInSignature{
			{int64_type, []builtInType{any_type_supports_grouping}}},
	})
	register(builtInFunction{"approx_quantiles", aggregate,
		[]builtInSignature{
			{array_any, []builtInType{any_type_comparable,
				int64_type_non_null_positive_non_agg},
			}},
	})
	register(builtInFunction{"approx_top_count", aggregate,
		[]builtInSignature{
			{any_type, []builtInType{any_type_supports_grouping,
				int64_type_non_null_positive_non_agg},
			}},
	})
	register(builtInFunction{"approx_top_sum", aggregate,
		[]builtInSignature{
			{any_type, []builtInType{any_type_supports_grouping, int64_type,
				int64_type_non_null_positive_non_agg},
			},
			{any_type, []builtInType{any_type_supports_grouping,
				uint64_type,
				int64_type_non_null_positive_non_agg},
			},
			{any_type, []builtInType{any_type_supports_grouping,
				double_type,
				int64_type_non_null_positive_non_agg},
			},
			{any_type, []builtInType{any_type_supports_grouping,
				numeric_type,
				int64_type_non_null_positive_non_agg},
			}},
	})
	register(builtInFunction{"corr", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"covar_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"covar_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"corr", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type, numeric_type}},
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"covar_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type, numeric_type}},
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"covar_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type, numeric_type}},
			{double_type, []builtInType{double_type, double_type}}},
	})
	register(builtInFunction{"stddev_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type}}},
	})
	register(builtInFunction{"stddev_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type}}},
	})
	register(builtInFunction{"var_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type}}},
	})
	register(builtInFunction{"var_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{double_type}},
		},
	})
	register(builtInFunction{"stddev_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type}},
			{double_type, []builtInType{double_type}}},
	})
	register(builtInFunction{"stddev_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type}},
			{double_type, []builtInType{double_type}},
		},
	})
	register(builtInFunction{"var_pop", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type}},
			{double_type, []builtInType{double_type}}},
	})
	register(builtInFunction{"var_samp", aggregate,
		[]builtInSignature{
			{double_type, []builtInType{numeric_type}},
			{double_type, []builtInType{double_type}},
		},
	})
	register(builtInFunction{"dense_rank", analytic,
		[]builtInSignature{
			{int64_type, []builtInType{}},
		},
	})
	register(builtInFunction{"rank", analytic,
		[]builtInSignature{
			{int64_type, []builtInType{}}},
	})
	register(builtInFunction{"percent_rank", analytic,
		[]builtInSignature{
			{double_type, []builtInType{}},
		},
	})
	register(builtInFunction{"cume_dist", analytic,
		[]builtInSignature{
			{double_type, []builtInType{}},
		},
	})
	register(builtInFunction{"ntile", analytic,
		[]builtInSignature{
			{int64_type, []builtInType{int64_type_non_null_positive_non_agg}},
		},
	})
	register(builtInFunction{"row_number", analytic,
		[]builtInSignature{
			{int64_type, []builtInType{}},
		},
	})
	register(builtInFunction{"lead", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type, int64_type_optional_non_null_non_agg, any_type_optional}},
		},
	})
	register(builtInFunction{"lag", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type, int64_type_optional_non_null_non_agg, any_type_optional}},
		},
	})
	register(builtInFunction{"first_value", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type_non_null}},
		},
	})
	register(builtInFunction{"last_value", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type_non_null}},
		},
	})
	register(builtInFunction{"nth_value", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type, int64_type_non_null_positive_non_agg}},
		},
	})
	register(builtInFunction{"percentile_cont", analytic,
		[]builtInSignature{
			{double_type, []builtInType{double_type, double_type_between_0_and_1}},
		},
	})
	register(builtInFunction{"percentile_disc", analytic,
		[]builtInSignature{
			{any_type, []builtInType{any_type_comparable, double_type_between_0_and_1}},
		},
	})
	register(builtInFunction{"$equal", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$not_equal", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$less", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$less_or_equal", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$greater_or_equal", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$greater", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type}},
			{bool_type, []builtInType{int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type}},
		},
	})
	register(builtInFunction{"$between", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type, any_type}},
		},
	})
	register(builtInFunction{"$between", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{int64_type, uint64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, int64_type, uint64_type}},
			{bool_type, []builtInType{uint64_type, uint64_type, int64_type}},
			{bool_type, []builtInType{uint64_type, int64_type, int64_type}},
			{bool_type, []builtInType{int64_type, uint64_type, int64_type}},
			{bool_type, []builtInType{int64_type, int64_type, uint64_type}},
			{bool_type, []builtInType{any_type, any_type, any_type}},
		},
	})
	register(builtInFunction{"$like", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{string_type, string_type}},
			{bool_type, []builtInType{byte_type, byte_type}},
		},
	})
	register(builtInFunction{"$in", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, any_type_repeated}},
		},
	})
	register(builtInFunction{"$in_array", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type, array_any}},
		},
	})
	register(builtInFunction{"$is_null", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{any_type}},
		},
	})
	register(builtInFunction{"$is_true", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type}},
		},
	})
	register(builtInFunction{"$is_false", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type}},
		},
	})
	register(builtInFunction{"$and", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type, bool_type_repeated}},
		},
	})
	register(builtInFunction{"$not", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type}},
		},
	})
	register(builtInFunction{"$or", scalar,
		[]builtInSignature{
			{bool_type, []builtInType{bool_type, bool_type_repeated}},
		},
	})
	return all
}
