package opt

type Function int

const (
	FN_ABS Function = iota
	FN_ACOS
	FN_ACOSH
	FN_ADD
	FN_AEAD_DECRYPT_BYTES
	FN_AEAD_DECRYPT_STRING
	FN_AEAD_ENCRYPT
	FN_AND
	FN_ANY_VALUE
	FN_APPROX_COUNT_DISTINCT
	FN_APPROX_QUANTILES
	FN_APPROX_TOP_COUNT
	FN_APPROX_TOP_SUM
	FN_ARRAY_AGG
	FN_ARRAY_AT_OFFSET
	FN_ARRAY_AT_ORDINAL
	FN_ARRAY_CONCAT
	FN_ARRAY_CONCAT_AGG
	FN_ARRAY_LENGTH
	FN_ARRAY_REVERSE
	FN_ASIN
	FN_ASINH
	FN_ATAN
	FN_ATAN2
	FN_ATANH
	FN_AVG
	FN_BETWEEN
	FN_BIT_AND
	FN_BIT_CAST_TO_INT32
	FN_BIT_CAST_TO_INT64
	FN_BIT_CAST_TO_UINT32
	FN_BIT_CAST_TO_UINT64
	FN_BIT_COUNT
	FN_BIT_OR
	FN_BIT_XOR
	FN_BITWISE_AND
	FN_BITWISE_LEFT_SHIFT
	FN_BITWISE_NOT
	FN_BITWISE_OR
	FN_BITWISE_RIGHT_SHIFT
	FN_BITWISE_XOR
	FN_BYTE_LENGTH
	FN_CASE_NO_VALUE
	FN_CASE_WITH_VALUE
	FN_CEIL
	FN_CHAR_LENGTH
	FN_COALESCE
	FN_CONCAT
	FN_CORR
	FN_COS
	FN_COSH
	FN_COUNT
	FN_COUNT_STAR
	FN_COUNTIF
	FN_COVAR_POP
	FN_COVAR_SAMP
	FN_CUME_DIST
	FN_CURRENT_DATE
	FN_CURRENT_DATETIME
	FN_CURRENT_TIME
	FN_CURRENT_TIMESTAMP
	FN_DATE
	FN_DATE_ADD
	FN_DATE_DIFF
	FN_DATE_FROM_UNIX_DATE
	FN_DATE_SUB
	FN_DATE_TRUNC
	FN_DATETIME
	FN_DATETIME_ADD
	FN_DATETIME_DIFF
	FN_DATETIME_SUB
	FN_DATETIME_TRUNC
	FN_DENSE_RANK
	FN_DIV
	FN_DIVIDE
	FN_ENDS_WITH
	FN_EQUAL
	FN_ERROR
	FN_EXP
	FN_EXTRACT
	FN_EXTRACT_DATE
	FN_EXTRACT_DATETIME
	FN_EXTRACT_TIME
	FN_FARM_FINGERPRINT
	FN_FIRST_VALUE
	FN_FLOOR
	FN_FORMAT_DATE
	FN_FORMAT_DATETIME
	FN_FORMAT_TIME
	FN_FORMAT_TIMESTAMP
	FN_FROM_BASE32
	FN_FROM_BASE64
	FN_FROM_HEX
	FN_FROM_PROTO
	FN_GENERATE_ARRAY
	FN_GENERATE_DATE_ARRAY
	FN_GENERATE_TIMESTAMP_ARRAY
	FN_GENERATE_UUID
	FN_GREATER
	FN_GREATER_OR_EQUAL
	FN_GREATEST
	FN_HLL_COUNT_EXTRACT
	FN_HLL_COUNT_INIT
	FN_HLL_COUNT_MERGE
	FN_HLL_COUNT_MERGE_PARTIAL
	FN_IEEE_DIVIDE
	FN_IF
	FN_IFNULL
	FN_IN
	FN_IN_ARRAY
	FN_IS_FALSE
	FN_IS_INF
	FN_IS_NAN
	FN_IS_NULL
	FN_IS_TRUE
	FN_JSON_EXTRACT
	FN_JSON_EXTRACT_ARRAY
	FN_JSON_EXTRACT_SCALAR
	FN_JSON_QUERY
	FN_JSON_VALUE
	FN_KEYS_KEYSET_FROM_JSON
	FN_KEYS_KEYSET_LENGTH
	FN_KEYS_KEYSET_TO_JSON
	FN_KEYS_NEW_KEYSET
	FN_KEYS_ROTATE_KEYSET
	FN_KMS_DECRYPT_BYTES
	FN_KMS_DECRYPT_STRING
	FN_KMS_ENCRYPT
	FN_LAG
	FN_LAST_VALUE
	FN_LEAD
	FN_LEAST
	FN_LENGTH
	FN_LESS
	FN_LESS_OR_EQUAL
	FN_LIKE
	FN_LN
	FN_LOG
	FN_LOG10
	FN_LOGICAL_AND
	FN_LOGICAL_OR
	FN_LOWER
	FN_LPAD
	FN_LTRIM
	FN_MAKE_ARRAY
	FN_MAX
	FN_MD5
	FN_MIN
	FN_MOD
	FN_MULTIPLY
	FN_NET_HOST
	FN_NET_IP_FROM_STRING
	FN_NET_IP_NET_MASK
	FN_NET_IP_TO_STRING
	FN_NET_IPV4_FROM_INT64
	FN_NET_IPV4_TO_INT64
	FN_NET_PUBLIC_SUFFIX
	FN_NET_REG_DOMAIN
	FN_NET_SAFE_IP_FROM_STRING
	FN_NORMALIZE
	FN_NOT
	FN_NOT_EQUAL
	FN_NTH_VALUE
	FN_NTILE
	FN_NULLIF
	FN_OR
	FN_PARSE_DATE
	FN_PARSE_DATETIME
	FN_PARSE_TIME
	FN_PARSE_TIMESTAMP
	FN_PERCENT_RANK
	FN_PERCENTILE_CONT
	FN_PERCENTILE_DISC
	FN_POW
	FN_PROTO_DEFAULT_IF_NULL
	FN_RAND
	FN_RANGE_BUCKET
	FN_RANK
	FN_REGEXP_CONTAINS
	FN_REGEXP_EXTRACT
	FN_REGEXP_EXTRACT_ALL
	FN_REGEXP_REPLACE
	FN_REGEXP_MATCH
	FN_REPEAT
	FN_REPLACE
	FN_REVERSE
	FN_ROUND
	FN_ROW_NUMBER
	FN_RPAD
	FN_RTRIM
	FN_SAFE_ADD
	FN_SAFE_ARRAY_AT_OFFSET
	FN_SAFE_ARRAY_AT_ORDINAL
	FN_SAFE_DIVIDE
	FN_SAFE_MULTIPLY
	FN_SAFE_NEGATE
	FN_SAFE_SUBTRACT
	FN_SCALAR
	FN_SESSION_USER
	FN_SHA1
	FN_SHA256
	FN_SHA512
	FN_SIGN
	FN_SIN
	FN_SINH
	FN_SPLIT
	FN_SQRT
	FN_STARTS_WITH
	FN_STDDEV_POP
	FN_STDDEV_SAMP
	FN_STRING
	FN_STRING_AGG
	FN_STRPOS
	FN_SUBSTR
	FN_SUBTRACT
	FN_SUM
	FN_TAN
	FN_TANH
	FN_TIME
	FN_TIME_ADD
	FN_TIME_DIFF
	FN_TIME_SUB
	FN_TIME_TRUNC
	FN_TIMESTAMP
	FN_TIMESTAMP_ADD
	FN_TIMESTAMP_DIFF
	FN_TIMESTAMP_FROM_UNIX_MICROS
	FN_TIMESTAMP_FROM_UNIX_MILLIS
	FN_TIMESTAMP_FROM_UNIX_SECONDS
	FN_TIMESTAMP_MICROS
	FN_TIMESTAMP_MILLIS
	FN_TIMESTAMP_SECONDS
	FN_TIMESTAMP_SUB
	FN_TIMESTAMP_TRUNC
	FN_TO_BASE32
	FN_TO_BASE64
	FN_TO_HEX
	FN_TO_JSON_STRING
	FN_TO_PROTO
	FN_TRIM
	FN_TRUNC
	FN_UNARY_MINUS
	FN_UNIX_DATE
	FN_UNIX_SECONDS_FROM_TIMESTAMP
	FN_UNIX_MILLIS_FROM_TIMESTAMP
	FN_UNIX_MICROS_FROM_TIMESTAMP
	FN_UPPER
	FN_VAR_POP
	FN_VAR_SAMP
)

func (f Function) Name() string {
	switch f {
	case FN_ABS:
		return "ZetaSQL:abs"
	case FN_ACOS:
		return "ZetaSQL:acos"
	case FN_ACOSH:
		return "ZetaSQL:acosh"
	case FN_ADD:
		return "ZetaSQL:$add"
	case FN_AEAD_DECRYPT_BYTES:
		return "ZetaSQL:aead.decrypt_bytes"
	case FN_AEAD_DECRYPT_STRING:
		return "ZetaSQL:aead.decrypt_string"
	case FN_AEAD_ENCRYPT:
		return "ZetaSQL:aead.encrypt"
	case FN_AND:
		return "ZetaSQL:$and"
	case FN_ANY_VALUE:
		return "ZetaSQL:any_value"
	case FN_APPROX_COUNT_DISTINCT:
		return "ZetaSQL:approx_count_distinct"
	case FN_APPROX_QUANTILES:
		return "ZetaSQL:approx_quantiles"
	case FN_APPROX_TOP_COUNT:
		return "ZetaSQL:approx_top_count"
	case FN_APPROX_TOP_SUM:
		return "ZetaSQL:approx_top_sum"
	case FN_ARRAY_AGG:
		return "ZetaSQL:array_agg"
	case FN_ARRAY_AT_OFFSET:
		return "ZetaSQL:$array_at_offset"
	case FN_ARRAY_AT_ORDINAL:
		return "ZetaSQL:$array_at_ordinal"
	case FN_ARRAY_CONCAT:
		return "ZetaSQL:array_concat"
	case FN_ARRAY_CONCAT_AGG:
		return "ZetaSQL:array_concat_agg"
	case FN_ARRAY_LENGTH:
		return "ZetaSQL:array_length"
	case FN_ARRAY_REVERSE:
		return "ZetaSQL:array_reverse"
	case FN_ASIN:
		return "ZetaSQL:asin"
	case FN_ASINH:
		return "ZetaSQL:asinh"
	case FN_ATAN:
		return "ZetaSQL:atan"
	case FN_ATAN2:
		return "ZetaSQL:atan2"
	case FN_ATANH:
		return "ZetaSQL:atanh"
	case FN_AVG:
		return "ZetaSQL:avg"
	case FN_BETWEEN:
		return "ZetaSQL:$between"
	case FN_BIT_AND:
		return "ZetaSQL:bit_and"
	case FN_BIT_CAST_TO_INT32:
		return "ZetaSQL:bit_cast_to_int32"
	case FN_BIT_CAST_TO_INT64:
		return "ZetaSQL:bit_cast_to_int64"
	case FN_BIT_CAST_TO_UINT32:
		return "ZetaSQL:bit_cast_to_uint32"
	case FN_BIT_CAST_TO_UINT64:
		return "ZetaSQL:bit_cast_to_uint64"
	case FN_BIT_COUNT:
		return "ZetaSQL:bit_count"
	case FN_BIT_OR:
		return "ZetaSQL:bit_or"
	case FN_BIT_XOR:
		return "ZetaSQL:bit_xor"
	case FN_BITWISE_AND:
		return "ZetaSQL:$bitwise_and"
	case FN_BITWISE_LEFT_SHIFT:
		return "ZetaSQL:$bitwise_left_shift"
	case FN_BITWISE_NOT:
		return "ZetaSQL:$bitwise_not"
	case FN_BITWISE_OR:
		return "ZetaSQL:$bitwise_or"
	case FN_BITWISE_RIGHT_SHIFT:
		return "ZetaSQL:$bitwise_right_shift"
	case FN_BITWISE_XOR:
		return "ZetaSQL:$bitwise_xor"
	case FN_BYTE_LENGTH:
		return "ZetaSQL:byte_length"
	case FN_CASE_NO_VALUE:
		return "ZetaSQL:$case_no_value"
	case FN_CASE_WITH_VALUE:
		return "ZetaSQL:$case_with_value"
	case FN_CEIL:
		return "ZetaSQL:ceil"
	case FN_CHAR_LENGTH:
		return "ZetaSQL:char_length"
	case FN_COALESCE:
		return "ZetaSQL:coalesce"
	case FN_CONCAT:
		return "ZetaSQL:concat"
	case FN_CORR:
		return "ZetaSQL:corr"
	case FN_COS:
		return "ZetaSQL:cos"
	case FN_COSH:
		return "ZetaSQL:cosh"
	case FN_COUNT:
		return "ZetaSQL:count"
	case FN_COUNT_STAR:
		return "ZetaSQL:$count_star"
	case FN_COUNTIF:
		return "ZetaSQL:countif"
	case FN_COVAR_POP:
		return "ZetaSQL:covar_pop"
	case FN_COVAR_SAMP:
		return "ZetaSQL:covar_samp"
	case FN_CUME_DIST:
		return "ZetaSQL:cume_dist"
	case FN_CURRENT_DATE:
		return "ZetaSQL:current_date"
	case FN_CURRENT_DATETIME:
		return "ZetaSQL:current_datetime"
	case FN_CURRENT_TIME:
		return "ZetaSQL:current_time"
	case FN_CURRENT_TIMESTAMP:
		return "ZetaSQL:current_timestamp"
	case FN_DATE:
		return "ZetaSQL:date"
	case FN_DATE_ADD:
		return "ZetaSQL:date_add"
	case FN_DATE_DIFF:
		return "ZetaSQL:date_diff"
	case FN_DATE_FROM_UNIX_DATE:
		return "ZetaSQL:date_from_unix_date"
	case FN_DATE_SUB:
		return "ZetaSQL:date_sub"
	case FN_DATE_TRUNC:
		return "ZetaSQL:date_trunc"
	case FN_DATETIME:
		return "ZetaSQL:datetime"
	case FN_DATETIME_ADD:
		return "ZetaSQL:datetime_add"
	case FN_DATETIME_DIFF:
		return "ZetaSQL:datetime_diff"
	case FN_DATETIME_SUB:
		return "ZetaSQL:datetime_sub"
	case FN_DATETIME_TRUNC:
		return "ZetaSQL:datetime_trunc"
	case FN_DENSE_RANK:
		return "ZetaSQL:dense_rank"
	case FN_DIV:
		return "ZetaSQL:div"
	case FN_DIVIDE:
		return "ZetaSQL:$divide"
	case FN_ENDS_WITH:
		return "ZetaSQL:ends_with"
	case FN_EQUAL:
		return "ZetaSQL:$equal"
	case FN_ERROR:
		return "ZetaSQL:error"
	case FN_EXP:
		return "ZetaSQL:exp"
	case FN_EXTRACT:
		return "ZetaSQL:$extract"
	case FN_EXTRACT_DATE:
		return "ZetaSQL:$extract_date"
	case FN_EXTRACT_DATETIME:
		return "ZetaSQL:$extract_datetime"
	case FN_EXTRACT_TIME:
		return "ZetaSQL:$extract_time"
	case FN_FARM_FINGERPRINT:
		return "ZetaSQL:farm_fingerprint"
	case FN_FIRST_VALUE:
		return "ZetaSQL:first_value"
	case FN_FLOOR:
		return "ZetaSQL:floor"
	case FN_FORMAT_DATE:
		return "ZetaSQL:format_date"
	case FN_FORMAT_DATETIME:
		return "ZetaSQL:format_datetime"
	case FN_FORMAT_TIME:
		return "ZetaSQL:format_time"
	case FN_FORMAT_TIMESTAMP:
		return "ZetaSQL:format_timestamp"
	case FN_FROM_BASE32:
		return "ZetaSQL:from_base32"
	case FN_FROM_BASE64:
		return "ZetaSQL:from_base64"
	case FN_FROM_HEX:
		return "ZetaSQL:from_hex"
	case FN_FROM_PROTO:
		return "ZetaSQL:from_proto"
	case FN_GENERATE_ARRAY:
		return "ZetaSQL:generate_array"
	case FN_GENERATE_DATE_ARRAY:
		return "ZetaSQL:generate_date_array"
	case FN_GENERATE_TIMESTAMP_ARRAY:
		return "ZetaSQL:generate_timestamp_array"
	case FN_GENERATE_UUID:
		return "ZetaSQL:generate_uuid"
	case FN_GREATER:
		return "ZetaSQL:$greater"
	case FN_GREATER_OR_EQUAL:
		return "ZetaSQL:$greater_or_equal"
	case FN_GREATEST:
		return "ZetaSQL:greatest"
	case FN_HLL_COUNT_EXTRACT:
		return "ZetaSQL:hll_count.$extract"
	case FN_HLL_COUNT_INIT:
		return "ZetaSQL:hll_count.init"
	case FN_HLL_COUNT_MERGE:
		return "ZetaSQL:hll_count.merge"
	case FN_HLL_COUNT_MERGE_PARTIAL:
		return "ZetaSQL:hll_count.merge_partial"
	case FN_IEEE_DIVIDE:
		return "ZetaSQL:ieee_divide"
	case FN_IF:
		return "ZetaSQL:if"
	case FN_IFNULL:
		return "ZetaSQL:ifnull"
	case FN_IN:
		return "ZetaSQL:$in"
	case FN_IN_ARRAY:
		return "ZetaSQL:$in_array"
	case FN_IS_FALSE:
		return "ZetaSQL:$is_false"
	case FN_IS_INF:
		return "ZetaSQL:is_inf"
	case FN_IS_NAN:
		return "ZetaSQL:is_nan"
	case FN_IS_NULL:
		return "ZetaSQL:$is_null"
	case FN_IS_TRUE:
		return "ZetaSQL:$is_true"
	case FN_JSON_EXTRACT:
		return "ZetaSQL:json_extract"
	case FN_JSON_EXTRACT_ARRAY:
		return "ZetaSQL:json_extract_array"
	case FN_JSON_EXTRACT_SCALAR:
		return "ZetaSQL:json_extract_scalar"
	case FN_JSON_QUERY:
		return "ZetaSQL:json_query"
	case FN_JSON_VALUE:
		return "ZetaSQL:json_value"
	case FN_KEYS_KEYSET_FROM_JSON:
		return "ZetaSQL:keys.keyset_from_json"
	case FN_KEYS_KEYSET_LENGTH:
		return "ZetaSQL:keys.keyset_length"
	case FN_KEYS_KEYSET_TO_JSON:
		return "ZetaSQL:keys.keyset_to_json"
	case FN_KEYS_NEW_KEYSET:
		return "ZetaSQL:keys.new_keyset"
	case FN_KEYS_ROTATE_KEYSET:
		return "ZetaSQL:keys.rotate_keyset"
	case FN_KMS_DECRYPT_BYTES:
		return "ZetaSQL:kms.decrypt_bytes"
	case FN_KMS_DECRYPT_STRING:
		return "ZetaSQL:kms.decrypt_string"
	case FN_KMS_ENCRYPT:
		return "ZetaSQL:kms.encrypt"
	case FN_LAG:
		return "ZetaSQL:lag"
	case FN_LAST_VALUE:
		return "ZetaSQL:last_value"
	case FN_LEAD:
		return "ZetaSQL:lead"
	case FN_LEAST:
		return "ZetaSQL:least"
	case FN_LENGTH:
		return "ZetaSQL:length"
	case FN_LESS:
		return "ZetaSQL:$less"
	case FN_LESS_OR_EQUAL:
		return "ZetaSQL:$less_or_equal"
	case FN_LIKE:
		return "ZetaSQL:$like"
	case FN_LN:
		return "ZetaSQL:ln"
	case FN_LOG:
		return "ZetaSQL:log"
	case FN_LOG10:
		return "ZetaSQL:log10"
	case FN_LOGICAL_AND:
		return "ZetaSQL:logical_and"
	case FN_LOGICAL_OR:
		return "ZetaSQL:logical_or"
	case FN_LOWER:
		return "ZetaSQL:lower"
	case FN_LPAD:
		return "ZetaSQL:lpad"
	case FN_LTRIM:
		return "ZetaSQL:ltrim"
	case FN_MAKE_ARRAY:
		return "ZetaSQL:$make_array"
	case FN_MAX:
		return "ZetaSQL:max"
	case FN_MD5:
		return "ZetaSQL:md5"
	case FN_MIN:
		return "ZetaSQL:min"
	case FN_MOD:
		return "ZetaSQL:mod"
	case FN_MULTIPLY:
		return "ZetaSQL:$multiply"
	case FN_NET_HOST:
		return "ZetaSQL:net.host"
	case FN_NET_IP_FROM_STRING:
		return "ZetaSQL:net.ip_from_string"
	case FN_NET_IP_NET_MASK:
		return "ZetaSQL:net.ip_net_mask"
	case FN_NET_IP_TO_STRING:
		return "ZetaSQL:net.ip_to_string"
	case FN_NET_IPV4_FROM_INT64:
		return "ZetaSQL:net.ipv4_from_int64"
	case FN_NET_IPV4_TO_INT64:
		return "ZetaSQL:net.ipv4_to_int64"
	case FN_NET_PUBLIC_SUFFIX:
		return "ZetaSQL:net.public_suffix"
	case FN_NET_REG_DOMAIN:
		return "ZetaSQL:net.reg_domain"
	case FN_NET_SAFE_IP_FROM_STRING:
		return "ZetaSQL:net.safe_ip_from_string"
	case FN_NORMALIZE:
		return "ZetaSQL:normalize"
	case FN_NOT:
		return "ZetaSQL:$not"
	case FN_NOT_EQUAL:
		return "ZetaSQL:$not_equal"
	case FN_NTH_VALUE:
		return "ZetaSQL:nth_value"
	case FN_NTILE:
		return "ZetaSQL:ntile"
	case FN_NULLIF:
		return "ZetaSQL:nullif"
	case FN_OR:
		return "ZetaSQL:$or"
	case FN_PARSE_DATE:
		return "ZetaSQL:parse_date"
	case FN_PARSE_DATETIME:
		return "ZetaSQL:parse_datetime"
	case FN_PARSE_TIME:
		return "ZetaSQL:parse_time"
	case FN_PARSE_TIMESTAMP:
		return "ZetaSQL:parse_timestamp"
	case FN_PERCENT_RANK:
		return "ZetaSQL:percent_rank"
	case FN_PERCENTILE_CONT:
		return "ZetaSQL:percentile_cont"
	case FN_PERCENTILE_DISC:
		return "ZetaSQL:percentile_disc"
	case FN_POW:
		return "ZetaSQL:pow"
	case FN_PROTO_DEFAULT_IF_NULL:
		return "ZetaSQL:proto_default_if_null"
	case FN_RAND:
		return "ZetaSQL:rand"
	case FN_RANGE_BUCKET:
		return "ZetaSQL:range_bucket"
	case FN_RANK:
		return "ZetaSQL:rank"
	case FN_REGEXP_CONTAINS:
		return "ZetaSQL:regexp_contains"
	case FN_REGEXP_EXTRACT:
		return "ZetaSQL:regexp_extract"
	case FN_REGEXP_EXTRACT_ALL:
		return "ZetaSQL:regexp_extract_all"
	case FN_REGEXP_REPLACE:
		return "ZetaSQL:regexp_replace"
	case FN_REGEXP_MATCH:
		return "ZetaSQL:regexp_match"
	case FN_REPEAT:
		return "ZetaSQL:repeat"
	case FN_REPLACE:
		return "ZetaSQL:replace"
	case FN_REVERSE:
		return "ZetaSQL:reverse"
	case FN_ROUND:
		return "ZetaSQL:round"
	case FN_ROW_NUMBER:
		return "ZetaSQL:row_number"
	case FN_RPAD:
		return "ZetaSQL:rpad"
	case FN_RTRIM:
		return "ZetaSQL:rtrim"
	case FN_SAFE_ADD:
		return "ZetaSQL:safe_add"
	case FN_SAFE_ARRAY_AT_OFFSET:
		return "ZetaSQL:$safe_array_at_offset"
	case FN_SAFE_ARRAY_AT_ORDINAL:
		return "ZetaSQL:$safe_array_at_ordinal"
	case FN_SAFE_DIVIDE:
		return "ZetaSQL:safe_divide"
	case FN_SAFE_MULTIPLY:
		return "ZetaSQL:safe_multiply"
	case FN_SAFE_NEGATE:
		return "ZetaSQL:safe_negate"
	case FN_SAFE_SUBTRACT:
		return "ZetaSQL:safe_subtract"
	case FN_SCALAR:
		return "ZetaSQL:scalar"
	case FN_SESSION_USER:
		return "ZetaSQL:session_user"
	case FN_SHA1:
		return "ZetaSQL:sha1"
	case FN_SHA256:
		return "ZetaSQL:sha256"
	case FN_SHA512:
		return "ZetaSQL:sha512"
	case FN_SIGN:
		return "ZetaSQL:sign"
	case FN_SIN:
		return "ZetaSQL:sin"
	case FN_SINH:
		return "ZetaSQL:sinh"
	case FN_SPLIT:
		return "ZetaSQL:split"
	case FN_SQRT:
		return "ZetaSQL:sqrt"
	case FN_STARTS_WITH:
		return "ZetaSQL:starts_with"
	case FN_STDDEV_POP:
		return "ZetaSQL:stddev_pop"
	case FN_STDDEV_SAMP:
		return "ZetaSQL:stddev_samp"
	case FN_STRING:
		return "ZetaSQL:string"
	case FN_STRING_AGG:
		return "ZetaSQL:string_agg"
	case FN_STRPOS:
		return "ZetaSQL:strpos"
	case FN_SUBSTR:
		return "ZetaSQL:substr"
	case FN_SUBTRACT:
		return "ZetaSQL:$subtract"
	case FN_SUM:
		return "ZetaSQL:sum"
	case FN_TAN:
		return "ZetaSQL:tan"
	case FN_TANH:
		return "ZetaSQL:tanh"
	case FN_TIME:
		return "ZetaSQL:time"
	case FN_TIME_ADD:
		return "ZetaSQL:time_add"
	case FN_TIME_DIFF:
		return "ZetaSQL:time_diff"
	case FN_TIME_SUB:
		return "ZetaSQL:time_sub"
	case FN_TIME_TRUNC:
		return "ZetaSQL:time_trunc"
	case FN_TIMESTAMP:
		return "ZetaSQL:timestamp"
	case FN_TIMESTAMP_ADD:
		return "ZetaSQL:timestamp_add"
	case FN_TIMESTAMP_DIFF:
		return "ZetaSQL:timestamp_diff"
	case FN_TIMESTAMP_FROM_UNIX_MICROS:
		return "ZetaSQL:timestamp_from_unix_micros"
	case FN_TIMESTAMP_FROM_UNIX_MILLIS:
		return "ZetaSQL:timestamp_from_unix_millis"
	case FN_TIMESTAMP_FROM_UNIX_SECONDS:
		return "ZetaSQL:timestamp_from_unix_seconds"
	case FN_TIMESTAMP_MICROS:
		return "ZetaSQL:timestamp_micros"
	case FN_TIMESTAMP_MILLIS:
		return "ZetaSQL:timestamp_millis"
	case FN_TIMESTAMP_SECONDS:
		return "ZetaSQL:timestamp_seconds"
	case FN_TIMESTAMP_SUB:
		return "ZetaSQL:timestamp_sub"
	case FN_TIMESTAMP_TRUNC:
		return "ZetaSQL:timestamp_trunc"
	case FN_TO_BASE32:
		return "ZetaSQL:to_base32"
	case FN_TO_BASE64:
		return "ZetaSQL:to_base64"
	case FN_TO_HEX:
		return "ZetaSQL:to_hex"
	case FN_TO_JSON_STRING:
		return "ZetaSQL:to_json_string"
	case FN_TO_PROTO:
		return "ZetaSQL:to_proto"
	case FN_TRIM:
		return "ZetaSQL:trim"
	case FN_TRUNC:
		return "ZetaSQL:trunc"
	case FN_UNARY_MINUS:
		return "ZetaSQL:$unary_minus"
	case FN_UNIX_DATE:
		return "ZetaSQL:unix_date"
	case FN_UNIX_SECONDS_FROM_TIMESTAMP:
		return "ZetaSQL:unix_seconds"
	case FN_UNIX_MILLIS_FROM_TIMESTAMP:
		return "ZetaSQL:unix_millis"
	case FN_UNIX_MICROS_FROM_TIMESTAMP:
		return "ZetaSQL:unix_micros"
	case FN_UPPER:
		return "ZetaSQL:upper"
	case FN_VAR_POP:
		return "ZetaSQL:var_pop"
	case FN_VAR_SAMP:
		return "ZetaSQL:var_samp"
	default:
		panic(f)
	}
}

func parseBuiltInFn(name string) Function {
	switch name {
	case "ZetaSQL:abs":
		return FN_ABS
	case "ZetaSQL:acos":
		return FN_ACOS
	case "ZetaSQL:acosh":
		return FN_ACOSH
	case "ZetaSQL:$add":
		return FN_ADD
	case "ZetaSQL:aead.decrypt_bytes":
		return FN_AEAD_DECRYPT_BYTES
	case "ZetaSQL:aead.decrypt_string":
		return FN_AEAD_DECRYPT_STRING
	case "ZetaSQL:aead.encrypt":
		return FN_AEAD_ENCRYPT
	case "ZetaSQL:$and":
		return FN_AND
	case "ZetaSQL:any_value":
		return FN_ANY_VALUE
	case "ZetaSQL:approx_count_distinct":
		return FN_APPROX_COUNT_DISTINCT
	case "ZetaSQL:approx_quantiles":
		return FN_APPROX_QUANTILES
	case "ZetaSQL:approx_top_count":
		return FN_APPROX_TOP_COUNT
	case "ZetaSQL:approx_top_sum":
		return FN_APPROX_TOP_SUM
	case "ZetaSQL:array_agg":
		return FN_ARRAY_AGG
	case "ZetaSQL:$array_at_offset":
		return FN_ARRAY_AT_OFFSET
	case "ZetaSQL:$array_at_ordinal":
		return FN_ARRAY_AT_ORDINAL
	case "ZetaSQL:array_concat":
		return FN_ARRAY_CONCAT
	case "ZetaSQL:array_concat_agg":
		return FN_ARRAY_CONCAT_AGG
	case "ZetaSQL:array_length":
		return FN_ARRAY_LENGTH
	case "ZetaSQL:array_reverse":
		return FN_ARRAY_REVERSE
	case "ZetaSQL:asin":
		return FN_ASIN
	case "ZetaSQL:asinh":
		return FN_ASINH
	case "ZetaSQL:atan":
		return FN_ATAN
	case "ZetaSQL:atan2":
		return FN_ATAN2
	case "ZetaSQL:atanh":
		return FN_ATANH
	case "ZetaSQL:avg":
		return FN_AVG
	case "ZetaSQL:$between":
		return FN_BETWEEN
	case "ZetaSQL:bit_and":
		return FN_BIT_AND
	case "ZetaSQL:bit_cast_to_int32":
		return FN_BIT_CAST_TO_INT32
	case "ZetaSQL:bit_cast_to_int64":
		return FN_BIT_CAST_TO_INT64
	case "ZetaSQL:bit_cast_to_uint32":
		return FN_BIT_CAST_TO_UINT32
	case "ZetaSQL:bit_cast_to_uint64":
		return FN_BIT_CAST_TO_UINT64
	case "ZetaSQL:bit_count":
		return FN_BIT_COUNT
	case "ZetaSQL:bit_or":
		return FN_BIT_OR
	case "ZetaSQL:bit_xor":
		return FN_BIT_XOR
	case "ZetaSQL:$bitwise_and":
		return FN_BITWISE_AND
	case "ZetaSQL:$bitwise_left_shift":
		return FN_BITWISE_LEFT_SHIFT
	case "ZetaSQL:$bitwise_not":
		return FN_BITWISE_NOT
	case "ZetaSQL:$bitwise_or":
		return FN_BITWISE_OR
	case "ZetaSQL:$bitwise_right_shift":
		return FN_BITWISE_RIGHT_SHIFT
	case "ZetaSQL:$bitwise_xor":
		return FN_BITWISE_XOR
	case "ZetaSQL:byte_length":
		return FN_BYTE_LENGTH
	case "ZetaSQL:$case_no_value":
		return FN_CASE_NO_VALUE
	case "ZetaSQL:$case_with_value":
		return FN_CASE_WITH_VALUE
	case "ZetaSQL:ceil":
		return FN_CEIL
	case "ZetaSQL:char_length":
		return FN_CHAR_LENGTH
	case "ZetaSQL:coalesce":
		return FN_COALESCE
	case "ZetaSQL:concat":
		return FN_CONCAT
	case "ZetaSQL:corr":
		return FN_CORR
	case "ZetaSQL:cos":
		return FN_COS
	case "ZetaSQL:cosh":
		return FN_COSH
	case "ZetaSQL:count":
		return FN_COUNT
	case "ZetaSQL:$count_star":
		return FN_COUNT_STAR
	case "ZetaSQL:countif":
		return FN_COUNTIF
	case "ZetaSQL:covar_pop":
		return FN_COVAR_POP
	case "ZetaSQL:covar_samp":
		return FN_COVAR_SAMP
	case "ZetaSQL:cume_dist":
		return FN_CUME_DIST
	case "ZetaSQL:current_date":
		return FN_CURRENT_DATE
	case "ZetaSQL:current_datetime":
		return FN_CURRENT_DATETIME
	case "ZetaSQL:current_time":
		return FN_CURRENT_TIME
	case "ZetaSQL:current_timestamp":
		return FN_CURRENT_TIMESTAMP
	case "ZetaSQL:date":
		return FN_DATE
	case "ZetaSQL:date_add":
		return FN_DATE_ADD
	case "ZetaSQL:date_diff":
		return FN_DATE_DIFF
	case "ZetaSQL:date_from_unix_date":
		return FN_DATE_FROM_UNIX_DATE
	case "ZetaSQL:date_sub":
		return FN_DATE_SUB
	case "ZetaSQL:date_trunc":
		return FN_DATE_TRUNC
	case "ZetaSQL:datetime":
		return FN_DATETIME
	case "ZetaSQL:datetime_add":
		return FN_DATETIME_ADD
	case "ZetaSQL:datetime_diff":
		return FN_DATETIME_DIFF
	case "ZetaSQL:datetime_sub":
		return FN_DATETIME_SUB
	case "ZetaSQL:datetime_trunc":
		return FN_DATETIME_TRUNC
	case "ZetaSQL:dense_rank":
		return FN_DENSE_RANK
	case "ZetaSQL:div":
		return FN_DIV
	case "ZetaSQL:$divide":
		return FN_DIVIDE
	case "ZetaSQL:ends_with":
		return FN_ENDS_WITH
	case "ZetaSQL:$equal":
		return FN_EQUAL
	case "ZetaSQL:error":
		return FN_ERROR
	case "ZetaSQL:exp":
		return FN_EXP
	case "ZetaSQL:$extract":
		return FN_EXTRACT
	case "ZetaSQL:$extract_date":
		return FN_EXTRACT_DATE
	case "ZetaSQL:$extract_datetime":
		return FN_EXTRACT_DATETIME
	case "ZetaSQL:$extract_time":
		return FN_EXTRACT_TIME
	case "ZetaSQL:farm_fingerprint":
		return FN_FARM_FINGERPRINT
	case "ZetaSQL:first_value":
		return FN_FIRST_VALUE
	case "ZetaSQL:floor":
		return FN_FLOOR
	case "ZetaSQL:format_date":
		return FN_FORMAT_DATE
	case "ZetaSQL:format_datetime":
		return FN_FORMAT_DATETIME
	case "ZetaSQL:format_time":
		return FN_FORMAT_TIME
	case "ZetaSQL:format_timestamp":
		return FN_FORMAT_TIMESTAMP
	case "ZetaSQL:from_base32":
		return FN_FROM_BASE32
	case "ZetaSQL:from_base64":
		return FN_FROM_BASE64
	case "ZetaSQL:from_hex":
		return FN_FROM_HEX
	case "ZetaSQL:from_proto":
		return FN_FROM_PROTO
	case "ZetaSQL:generate_array":
		return FN_GENERATE_ARRAY
	case "ZetaSQL:generate_date_array":
		return FN_GENERATE_DATE_ARRAY
	case "ZetaSQL:generate_timestamp_array":
		return FN_GENERATE_TIMESTAMP_ARRAY
	case "ZetaSQL:generate_uuid":
		return FN_GENERATE_UUID
	case "ZetaSQL:$greater":
		return FN_GREATER
	case "ZetaSQL:$greater_or_equal":
		return FN_GREATER_OR_EQUAL
	case "ZetaSQL:greatest":
		return FN_GREATEST
	case "ZetaSQL:hll_count.$extract":
		return FN_HLL_COUNT_EXTRACT
	case "ZetaSQL:hll_count.init":
		return FN_HLL_COUNT_INIT
	case "ZetaSQL:hll_count.merge":
		return FN_HLL_COUNT_MERGE
	case "ZetaSQL:hll_count.merge_partial":
		return FN_HLL_COUNT_MERGE_PARTIAL
	case "ZetaSQL:ieee_divide":
		return FN_IEEE_DIVIDE
	case "ZetaSQL:if":
		return FN_IF
	case "ZetaSQL:ifnull":
		return FN_IFNULL
	case "ZetaSQL:$in":
		return FN_IN
	case "ZetaSQL:$in_array":
		return FN_IN_ARRAY
	case "ZetaSQL:$is_false":
		return FN_IS_FALSE
	case "ZetaSQL:is_inf":
		return FN_IS_INF
	case "ZetaSQL:is_nan":
		return FN_IS_NAN
	case "ZetaSQL:$is_null":
		return FN_IS_NULL
	case "ZetaSQL:$is_true":
		return FN_IS_TRUE
	case "ZetaSQL:json_extract":
		return FN_JSON_EXTRACT
	case "ZetaSQL:json_extract_array":
		return FN_JSON_EXTRACT_ARRAY
	case "ZetaSQL:json_extract_scalar":
		return FN_JSON_EXTRACT_SCALAR
	case "ZetaSQL:json_query":
		return FN_JSON_QUERY
	case "ZetaSQL:json_value":
		return FN_JSON_VALUE
	case "ZetaSQL:keys.keyset_from_json":
		return FN_KEYS_KEYSET_FROM_JSON
	case "ZetaSQL:keys.keyset_length":
		return FN_KEYS_KEYSET_LENGTH
	case "ZetaSQL:keys.keyset_to_json":
		return FN_KEYS_KEYSET_TO_JSON
	case "ZetaSQL:keys.new_keyset":
		return FN_KEYS_NEW_KEYSET
	case "ZetaSQL:keys.rotate_keyset":
		return FN_KEYS_ROTATE_KEYSET
	case "ZetaSQL:kms.decrypt_bytes":
		return FN_KMS_DECRYPT_BYTES
	case "ZetaSQL:kms.decrypt_string":
		return FN_KMS_DECRYPT_STRING
	case "ZetaSQL:kms.encrypt":
		return FN_KMS_ENCRYPT
	case "ZetaSQL:lag":
		return FN_LAG
	case "ZetaSQL:last_value":
		return FN_LAST_VALUE
	case "ZetaSQL:lead":
		return FN_LEAD
	case "ZetaSQL:least":
		return FN_LEAST
	case "ZetaSQL:length":
		return FN_LENGTH
	case "ZetaSQL:$less":
		return FN_LESS
	case "ZetaSQL:$less_or_equal":
		return FN_LESS_OR_EQUAL
	case "ZetaSQL:$like":
		return FN_LIKE
	case "ZetaSQL:ln":
		return FN_LN
	case "ZetaSQL:log":
		return FN_LOG
	case "ZetaSQL:log10":
		return FN_LOG10
	case "ZetaSQL:logical_and":
		return FN_LOGICAL_AND
	case "ZetaSQL:logical_or":
		return FN_LOGICAL_OR
	case "ZetaSQL:lower":
		return FN_LOWER
	case "ZetaSQL:lpad":
		return FN_LPAD
	case "ZetaSQL:ltrim":
		return FN_LTRIM
	case "ZetaSQL:$make_array":
		return FN_MAKE_ARRAY
	case "ZetaSQL:max":
		return FN_MAX
	case "ZetaSQL:md5":
		return FN_MD5
	case "ZetaSQL:min":
		return FN_MIN
	case "ZetaSQL:mod":
		return FN_MOD
	case "ZetaSQL:$multiply":
		return FN_MULTIPLY
	case "ZetaSQL:net.host":
		return FN_NET_HOST
	case "ZetaSQL:net.ip_from_string":
		return FN_NET_IP_FROM_STRING
	case "ZetaSQL:net.ip_net_mask":
		return FN_NET_IP_NET_MASK
	case "ZetaSQL:net.ip_to_string":
		return FN_NET_IP_TO_STRING
	case "ZetaSQL:net.ipv4_from_int64":
		return FN_NET_IPV4_FROM_INT64
	case "ZetaSQL:net.ipv4_to_int64":
		return FN_NET_IPV4_TO_INT64
	case "ZetaSQL:net.public_suffix":
		return FN_NET_PUBLIC_SUFFIX
	case "ZetaSQL:net.reg_domain":
		return FN_NET_REG_DOMAIN
	case "ZetaSQL:net.safe_ip_from_string":
		return FN_NET_SAFE_IP_FROM_STRING
	case "ZetaSQL:normalize":
		return FN_NORMALIZE
	case "ZetaSQL:$not":
		return FN_NOT
	case "ZetaSQL:$not_equal":
		return FN_NOT_EQUAL
	case "ZetaSQL:nth_value":
		return FN_NTH_VALUE
	case "ZetaSQL:ntile":
		return FN_NTILE
	case "ZetaSQL:nullif":
		return FN_NULLIF
	case "ZetaSQL:$or":
		return FN_OR
	case "ZetaSQL:parse_date":
		return FN_PARSE_DATE
	case "ZetaSQL:parse_datetime":
		return FN_PARSE_DATETIME
	case "ZetaSQL:parse_time":
		return FN_PARSE_TIME
	case "ZetaSQL:parse_timestamp":
		return FN_PARSE_TIMESTAMP
	case "ZetaSQL:percent_rank":
		return FN_PERCENT_RANK
	case "ZetaSQL:percentile_cont":
		return FN_PERCENTILE_CONT
	case "ZetaSQL:percentile_disc":
		return FN_PERCENTILE_DISC
	case "ZetaSQL:pow":
		return FN_POW
	case "ZetaSQL:proto_default_if_null":
		return FN_PROTO_DEFAULT_IF_NULL
	case "ZetaSQL:rand":
		return FN_RAND
	case "ZetaSQL:range_bucket":
		return FN_RANGE_BUCKET
	case "ZetaSQL:rank":
		return FN_RANK
	case "ZetaSQL:regexp_contains":
		return FN_REGEXP_CONTAINS
	case "ZetaSQL:regexp_extract":
		return FN_REGEXP_EXTRACT
	case "ZetaSQL:regexp_extract_all":
		return FN_REGEXP_EXTRACT_ALL
	case "ZetaSQL:regexp_replace":
		return FN_REGEXP_REPLACE
	case "ZetaSQL:regexp_match":
		return FN_REGEXP_MATCH
	case "ZetaSQL:repeat":
		return FN_REPEAT
	case "ZetaSQL:replace":
		return FN_REPLACE
	case "ZetaSQL:reverse":
		return FN_REVERSE
	case "ZetaSQL:round":
		return FN_ROUND
	case "ZetaSQL:row_number":
		return FN_ROW_NUMBER
	case "ZetaSQL:rpad":
		return FN_RPAD
	case "ZetaSQL:rtrim":
		return FN_RTRIM
	case "ZetaSQL:safe_add":
		return FN_SAFE_ADD
	case "ZetaSQL:$safe_array_at_offset":
		return FN_SAFE_ARRAY_AT_OFFSET
	case "ZetaSQL:$safe_array_at_ordinal":
		return FN_SAFE_ARRAY_AT_ORDINAL
	case "ZetaSQL:safe_divide":
		return FN_SAFE_DIVIDE
	case "ZetaSQL:safe_multiply":
		return FN_SAFE_MULTIPLY
	case "ZetaSQL:safe_negate":
		return FN_SAFE_NEGATE
	case "ZetaSQL:safe_subtract":
		return FN_SAFE_SUBTRACT
	case "ZetaSQL:scalar":
		return FN_SCALAR
	case "ZetaSQL:session_user":
		return FN_SESSION_USER
	case "ZetaSQL:sha1":
		return FN_SHA1
	case "ZetaSQL:sha256":
		return FN_SHA256
	case "ZetaSQL:sha512":
		return FN_SHA512
	case "ZetaSQL:sign":
		return FN_SIGN
	case "ZetaSQL:sin":
		return FN_SIN
	case "ZetaSQL:sinh":
		return FN_SINH
	case "ZetaSQL:split":
		return FN_SPLIT
	case "ZetaSQL:sqrt":
		return FN_SQRT
	case "ZetaSQL:starts_with":
		return FN_STARTS_WITH
	case "ZetaSQL:stddev_pop":
		return FN_STDDEV_POP
	case "ZetaSQL:stddev_samp":
		return FN_STDDEV_SAMP
	case "ZetaSQL:string":
		return FN_STRING
	case "ZetaSQL:string_agg":
		return FN_STRING_AGG
	case "ZetaSQL:strpos":
		return FN_STRPOS
	case "ZetaSQL:substr":
		return FN_SUBSTR
	case "ZetaSQL:$subtract":
		return FN_SUBTRACT
	case "ZetaSQL:sum":
		return FN_SUM
	case "ZetaSQL:tan":
		return FN_TAN
	case "ZetaSQL:tanh":
		return FN_TANH
	case "ZetaSQL:time":
		return FN_TIME
	case "ZetaSQL:time_add":
		return FN_TIME_ADD
	case "ZetaSQL:time_diff":
		return FN_TIME_DIFF
	case "ZetaSQL:time_sub":
		return FN_TIME_SUB
	case "ZetaSQL:time_trunc":
		return FN_TIME_TRUNC
	case "ZetaSQL:timestamp":
		return FN_TIMESTAMP
	case "ZetaSQL:timestamp_add":
		return FN_TIMESTAMP_ADD
	case "ZetaSQL:timestamp_diff":
		return FN_TIMESTAMP_DIFF
	case "ZetaSQL:timestamp_from_unix_micros":
		return FN_TIMESTAMP_FROM_UNIX_MICROS
	case "ZetaSQL:timestamp_from_unix_millis":
		return FN_TIMESTAMP_FROM_UNIX_MILLIS
	case "ZetaSQL:timestamp_from_unix_seconds":
		return FN_TIMESTAMP_FROM_UNIX_SECONDS
	case "ZetaSQL:timestamp_micros":
		return FN_TIMESTAMP_MICROS
	case "ZetaSQL:timestamp_millis":
		return FN_TIMESTAMP_MILLIS
	case "ZetaSQL:timestamp_seconds":
		return FN_TIMESTAMP_SECONDS
	case "ZetaSQL:timestamp_sub":
		return FN_TIMESTAMP_SUB
	case "ZetaSQL:timestamp_trunc":
		return FN_TIMESTAMP_TRUNC
	case "ZetaSQL:to_base32":
		return FN_TO_BASE32
	case "ZetaSQL:to_base64":
		return FN_TO_BASE64
	case "ZetaSQL:to_hex":
		return FN_TO_HEX
	case "ZetaSQL:to_json_string":
		return FN_TO_JSON_STRING
	case "ZetaSQL:to_proto":
		return FN_TO_PROTO
	case "ZetaSQL:trim":
		return FN_TRIM
	case "ZetaSQL:trunc":
		return FN_TRUNC
	case "ZetaSQL:$unary_minus":
		return FN_UNARY_MINUS
	case "ZetaSQL:unix_date":
		return FN_UNIX_DATE
	case "ZetaSQL:unix_seconds":
		return FN_UNIX_SECONDS_FROM_TIMESTAMP
	case "ZetaSQL:unix_millis":
		return FN_UNIX_MILLIS_FROM_TIMESTAMP
	case "ZetaSQL:unix_micros":
		return FN_UNIX_MICROS_FROM_TIMESTAMP
	case "ZetaSQL:upper":
		return FN_UPPER
	case "ZetaSQL:var_pop":
		return FN_VAR_POP
	case "ZetaSQL:var_samp":
		return FN_VAR_SAMP
	default:
		panic(name)
	}
}

func (f Function) String() string {
	switch f {
	case FN_ABS:
		return "FN_ABS"
	case FN_ACOS:
		return "FN_ACOS"
	case FN_ACOSH:
		return "FN_ACOSH"
	case FN_ADD:
		return "FN_ADD"
	case FN_AEAD_DECRYPT_BYTES:
		return "FN_AEAD_DECRYPT_BYTES"
	case FN_AEAD_DECRYPT_STRING:
		return "FN_AEAD_DECRYPT_STRING"
	case FN_AEAD_ENCRYPT:
		return "FN_AEAD_ENCRYPT"
	case FN_AND:
		return "FN_AND"
	case FN_ANY_VALUE:
		return "FN_ANY_VALUE"
	case FN_APPROX_COUNT_DISTINCT:
		return "FN_APPROX_COUNT_DISTINCT"
	case FN_APPROX_QUANTILES:
		return "FN_APPROX_QUANTILES"
	case FN_APPROX_TOP_COUNT:
		return "FN_APPROX_TOP_COUNT"
	case FN_APPROX_TOP_SUM:
		return "FN_APPROX_TOP_SUM"
	case FN_ARRAY_AGG:
		return "FN_ARRAY_AGG"
	case FN_ARRAY_AT_OFFSET:
		return "FN_ARRAY_AT_OFFSET"
	case FN_ARRAY_AT_ORDINAL:
		return "FN_ARRAY_AT_ORDINAL"
	case FN_ARRAY_CONCAT:
		return "FN_ARRAY_CONCAT"
	case FN_ARRAY_CONCAT_AGG:
		return "FN_ARRAY_CONCAT_AGG"
	case FN_ARRAY_LENGTH:
		return "FN_ARRAY_LENGTH"
	case FN_ARRAY_REVERSE:
		return "FN_ARRAY_REVERSE"
	case FN_ASIN:
		return "FN_ASIN"
	case FN_ASINH:
		return "FN_ASINH"
	case FN_ATAN:
		return "FN_ATAN"
	case FN_ATAN2:
		return "FN_ATAN2"
	case FN_ATANH:
		return "FN_ATANH"
	case FN_AVG:
		return "FN_AVG"
	case FN_BETWEEN:
		return "FN_BETWEEN"
	case FN_BIT_AND:
		return "FN_BIT_AND"
	case FN_BIT_CAST_TO_INT32:
		return "FN_BIT_CAST_TO_INT32"
	case FN_BIT_CAST_TO_INT64:
		return "FN_BIT_CAST_TO_INT64"
	case FN_BIT_CAST_TO_UINT32:
		return "FN_BIT_CAST_TO_UINT32"
	case FN_BIT_CAST_TO_UINT64:
		return "FN_BIT_CAST_TO_UINT64"
	case FN_BIT_COUNT:
		return "FN_BIT_COUNT"
	case FN_BIT_OR:
		return "FN_BIT_OR"
	case FN_BIT_XOR:
		return "FN_BIT_XOR"
	case FN_BITWISE_AND:
		return "FN_BITWISE_AND"
	case FN_BITWISE_LEFT_SHIFT:
		return "FN_BITWISE_LEFT_SHIFT"
	case FN_BITWISE_NOT:
		return "FN_BITWISE_NOT"
	case FN_BITWISE_OR:
		return "FN_BITWISE_OR"
	case FN_BITWISE_RIGHT_SHIFT:
		return "FN_BITWISE_RIGHT_SHIFT"
	case FN_BITWISE_XOR:
		return "FN_BITWISE_XOR"
	case FN_BYTE_LENGTH:
		return "FN_BYTE_LENGTH"
	case FN_CASE_NO_VALUE:
		return "FN_CASE_NO_VALUE"
	case FN_CASE_WITH_VALUE:
		return "FN_CASE_WITH_VALUE"
	case FN_CEIL:
		return "FN_CEIL"
	case FN_CHAR_LENGTH:
		return "FN_CHAR_LENGTH"
	case FN_COALESCE:
		return "FN_COALESCE"
	case FN_CONCAT:
		return "FN_CONCAT"
	case FN_CORR:
		return "FN_CORR"
	case FN_COS:
		return "FN_COS"
	case FN_COSH:
		return "FN_COSH"
	case FN_COUNT:
		return "FN_COUNT"
	case FN_COUNT_STAR:
		return "FN_COUNT_STAR"
	case FN_COUNTIF:
		return "FN_COUNTIF"
	case FN_COVAR_POP:
		return "FN_COVAR_POP"
	case FN_COVAR_SAMP:
		return "FN_COVAR_SAMP"
	case FN_CUME_DIST:
		return "FN_CUME_DIST"
	case FN_CURRENT_DATE:
		return "FN_CURRENT_DATE"
	case FN_CURRENT_DATETIME:
		return "FN_CURRENT_DATETIME"
	case FN_CURRENT_TIME:
		return "FN_CURRENT_TIME"
	case FN_CURRENT_TIMESTAMP:
		return "FN_CURRENT_TIMESTAMP"
	case FN_DATE:
		return "FN_DATE"
	case FN_DATE_ADD:
		return "FN_DATE_ADD"
	case FN_DATE_DIFF:
		return "FN_DATE_DIFF"
	case FN_DATE_FROM_UNIX_DATE:
		return "FN_DATE_FROM_UNIX_DATE"
	case FN_DATE_SUB:
		return "FN_DATE_SUB"
	case FN_DATE_TRUNC:
		return "FN_DATE_TRUNC"
	case FN_DATETIME:
		return "FN_DATETIME"
	case FN_DATETIME_ADD:
		return "FN_DATETIME_ADD"
	case FN_DATETIME_DIFF:
		return "FN_DATETIME_DIFF"
	case FN_DATETIME_SUB:
		return "FN_DATETIME_SUB"
	case FN_DATETIME_TRUNC:
		return "FN_DATETIME_TRUNC"
	case FN_DENSE_RANK:
		return "FN_DENSE_RANK"
	case FN_DIV:
		return "FN_DIV"
	case FN_DIVIDE:
		return "FN_DIVIDE"
	case FN_ENDS_WITH:
		return "FN_ENDS_WITH"
	case FN_EQUAL:
		return "FN_EQUAL"
	case FN_ERROR:
		return "FN_ERROR"
	case FN_EXP:
		return "FN_EXP"
	case FN_EXTRACT:
		return "FN_EXTRACT"
	case FN_EXTRACT_DATE:
		return "FN_EXTRACT_DATE"
	case FN_EXTRACT_DATETIME:
		return "FN_EXTRACT_DATETIME"
	case FN_EXTRACT_TIME:
		return "FN_EXTRACT_TIME"
	case FN_FARM_FINGERPRINT:
		return "FN_FARM_FINGERPRINT"
	case FN_FIRST_VALUE:
		return "FN_FIRST_VALUE"
	case FN_FLOOR:
		return "FN_FLOOR"
	case FN_FORMAT_DATE:
		return "FN_FORMAT_DATE"
	case FN_FORMAT_DATETIME:
		return "FN_FORMAT_DATETIME"
	case FN_FORMAT_TIME:
		return "FN_FORMAT_TIME"
	case FN_FORMAT_TIMESTAMP:
		return "FN_FORMAT_TIMESTAMP"
	case FN_FROM_BASE32:
		return "FN_FROM_BASE32"
	case FN_FROM_BASE64:
		return "FN_FROM_BASE64"
	case FN_FROM_HEX:
		return "FN_FROM_HEX"
	case FN_FROM_PROTO:
		return "FN_FROM_PROTO"
	case FN_GENERATE_ARRAY:
		return "FN_GENERATE_ARRAY"
	case FN_GENERATE_DATE_ARRAY:
		return "FN_GENERATE_DATE_ARRAY"
	case FN_GENERATE_TIMESTAMP_ARRAY:
		return "FN_GENERATE_TIMESTAMP_ARRAY"
	case FN_GENERATE_UUID:
		return "FN_GENERATE_UUID"
	case FN_GREATER:
		return "FN_GREATER"
	case FN_GREATER_OR_EQUAL:
		return "FN_GREATER_OR_EQUAL"
	case FN_GREATEST:
		return "FN_GREATEST"
	case FN_HLL_COUNT_EXTRACT:
		return "FN_HLL_COUNT_EXTRACT"
	case FN_HLL_COUNT_INIT:
		return "FN_HLL_COUNT_INIT"
	case FN_HLL_COUNT_MERGE:
		return "FN_HLL_COUNT_MERGE"
	case FN_HLL_COUNT_MERGE_PARTIAL:
		return "FN_HLL_COUNT_MERGE_PARTIAL"
	case FN_IEEE_DIVIDE:
		return "FN_IEEE_DIVIDE"
	case FN_IF:
		return "FN_IF"
	case FN_IFNULL:
		return "FN_IFNULL"
	case FN_IN:
		return "FN_IN"
	case FN_IN_ARRAY:
		return "FN_IN_ARRAY"
	case FN_IS_FALSE:
		return "FN_IS_FALSE"
	case FN_IS_INF:
		return "FN_IS_INF"
	case FN_IS_NAN:
		return "FN_IS_NAN"
	case FN_IS_NULL:
		return "FN_IS_NULL"
	case FN_IS_TRUE:
		return "FN_IS_TRUE"
	case FN_JSON_EXTRACT:
		return "FN_JSON_EXTRACT"
	case FN_JSON_EXTRACT_ARRAY:
		return "FN_JSON_EXTRACT_ARRAY"
	case FN_JSON_EXTRACT_SCALAR:
		return "FN_JSON_EXTRACT_SCALAR"
	case FN_JSON_QUERY:
		return "FN_JSON_QUERY"
	case FN_JSON_VALUE:
		return "FN_JSON_VALUE"
	case FN_KEYS_KEYSET_FROM_JSON:
		return "FN_KEYS_KEYSET_FROM_JSON"
	case FN_KEYS_KEYSET_LENGTH:
		return "FN_KEYS_KEYSET_LENGTH"
	case FN_KEYS_KEYSET_TO_JSON:
		return "FN_KEYS_KEYSET_TO_JSON"
	case FN_KEYS_NEW_KEYSET:
		return "FN_KEYS_NEW_KEYSET"
	case FN_KEYS_ROTATE_KEYSET:
		return "FN_KEYS_ROTATE_KEYSET"
	case FN_KMS_DECRYPT_BYTES:
		return "FN_KMS_DECRYPT_BYTES"
	case FN_KMS_DECRYPT_STRING:
		return "FN_KMS_DECRYPT_STRING"
	case FN_KMS_ENCRYPT:
		return "FN_KMS_ENCRYPT"
	case FN_LAG:
		return "FN_LAG"
	case FN_LAST_VALUE:
		return "FN_LAST_VALUE"
	case FN_LEAD:
		return "FN_LEAD"
	case FN_LEAST:
		return "FN_LEAST"
	case FN_LENGTH:
		return "FN_LENGTH"
	case FN_LESS:
		return "FN_LESS"
	case FN_LESS_OR_EQUAL:
		return "FN_LESS_OR_EQUAL"
	case FN_LIKE:
		return "FN_LIKE"
	case FN_LN:
		return "FN_LN"
	case FN_LOG:
		return "FN_LOG"
	case FN_LOG10:
		return "FN_LOG10"
	case FN_LOGICAL_AND:
		return "FN_LOGICAL_AND"
	case FN_LOGICAL_OR:
		return "FN_LOGICAL_OR"
	case FN_LOWER:
		return "FN_LOWER"
	case FN_LPAD:
		return "FN_LPAD"
	case FN_LTRIM:
		return "FN_LTRIM"
	case FN_MAKE_ARRAY:
		return "FN_MAKE_ARRAY"
	case FN_MAX:
		return "FN_MAX"
	case FN_MD5:
		return "FN_MD5"
	case FN_MIN:
		return "FN_MIN"
	case FN_MOD:
		return "FN_MOD"
	case FN_MULTIPLY:
		return "FN_MULTIPLY"
	case FN_NET_HOST:
		return "FN_NET_HOST"
	case FN_NET_IP_FROM_STRING:
		return "FN_NET_IP_FROM_STRING"
	case FN_NET_IP_NET_MASK:
		return "FN_NET_IP_NET_MASK"
	case FN_NET_IP_TO_STRING:
		return "FN_NET_IP_TO_STRING"
	case FN_NET_IPV4_FROM_INT64:
		return "FN_NET_IPV4_FROM_INT64"
	case FN_NET_IPV4_TO_INT64:
		return "FN_NET_IPV4_TO_INT64"
	case FN_NET_PUBLIC_SUFFIX:
		return "FN_NET_PUBLIC_SUFFIX"
	case FN_NET_REG_DOMAIN:
		return "FN_NET_REG_DOMAIN"
	case FN_NET_SAFE_IP_FROM_STRING:
		return "FN_NET_SAFE_IP_FROM_STRING"
	case FN_NORMALIZE:
		return "FN_NORMALIZE"
	case FN_NOT:
		return "FN_NOT"
	case FN_NOT_EQUAL:
		return "FN_NOT_EQUAL"
	case FN_NTH_VALUE:
		return "FN_NTH_VALUE"
	case FN_NTILE:
		return "FN_NTILE"
	case FN_NULLIF:
		return "FN_NULLIF"
	case FN_OR:
		return "FN_OR"
	case FN_PARSE_DATE:
		return "FN_PARSE_DATE"
	case FN_PARSE_DATETIME:
		return "FN_PARSE_DATETIME"
	case FN_PARSE_TIME:
		return "FN_PARSE_TIME"
	case FN_PARSE_TIMESTAMP:
		return "FN_PARSE_TIMESTAMP"
	case FN_PERCENT_RANK:
		return "FN_PERCENT_RANK"
	case FN_PERCENTILE_CONT:
		return "FN_PERCENTILE_CONT"
	case FN_PERCENTILE_DISC:
		return "FN_PERCENTILE_DISC"
	case FN_POW:
		return "FN_POW"
	case FN_PROTO_DEFAULT_IF_NULL:
		return "FN_PROTO_DEFAULT_IF_NULL"
	case FN_RAND:
		return "FN_RAND"
	case FN_RANGE_BUCKET:
		return "FN_RANGE_BUCKET"
	case FN_RANK:
		return "FN_RANK"
	case FN_REGEXP_CONTAINS:
		return "FN_REGEXP_CONTAINS"
	case FN_REGEXP_EXTRACT:
		return "FN_REGEXP_EXTRACT"
	case FN_REGEXP_EXTRACT_ALL:
		return "FN_REGEXP_EXTRACT_ALL"
	case FN_REGEXP_REPLACE:
		return "FN_REGEXP_REPLACE"
	case FN_REGEXP_MATCH:
		return "FN_REGEXP_MATCH"
	case FN_REPEAT:
		return "FN_REPEAT"
	case FN_REPLACE:
		return "FN_REPLACE"
	case FN_REVERSE:
		return "FN_REVERSE"
	case FN_ROUND:
		return "FN_ROUND"
	case FN_ROW_NUMBER:
		return "FN_ROW_NUMBER"
	case FN_RPAD:
		return "FN_RPAD"
	case FN_RTRIM:
		return "FN_RTRIM"
	case FN_SAFE_ADD:
		return "FN_SAFE_ADD"
	case FN_SAFE_ARRAY_AT_OFFSET:
		return "FN_SAFE_ARRAY_AT_OFFSET"
	case FN_SAFE_ARRAY_AT_ORDINAL:
		return "FN_SAFE_ARRAY_AT_ORDINAL"
	case FN_SAFE_DIVIDE:
		return "FN_SAFE_DIVIDE"
	case FN_SAFE_MULTIPLY:
		return "FN_SAFE_MULTIPLY"
	case FN_SAFE_NEGATE:
		return "FN_SAFE_NEGATE"
	case FN_SAFE_SUBTRACT:
		return "FN_SAFE_SUBTRACT"
	case FN_SCALAR:
		return "FN_SCALAR"
	case FN_SESSION_USER:
		return "FN_SESSION_USER"
	case FN_SHA1:
		return "FN_SHA1"
	case FN_SHA256:
		return "FN_SHA256"
	case FN_SHA512:
		return "FN_SHA512"
	case FN_SIGN:
		return "FN_SIGN"
	case FN_SIN:
		return "FN_SIN"
	case FN_SINH:
		return "FN_SINH"
	case FN_SPLIT:
		return "FN_SPLIT"
	case FN_SQRT:
		return "FN_SQRT"
	case FN_STARTS_WITH:
		return "FN_STARTS_WITH"
	case FN_STDDEV_POP:
		return "FN_STDDEV_POP"
	case FN_STDDEV_SAMP:
		return "FN_STDDEV_SAMP"
	case FN_STRING:
		return "FN_STRING"
	case FN_STRING_AGG:
		return "FN_STRING_AGG"
	case FN_STRPOS:
		return "FN_STRPOS"
	case FN_SUBSTR:
		return "FN_SUBSTR"
	case FN_SUBTRACT:
		return "FN_SUBTRACT"
	case FN_SUM:
		return "FN_SUM"
	case FN_TAN:
		return "FN_TAN"
	case FN_TANH:
		return "FN_TANH"
	case FN_TIME:
		return "FN_TIME"
	case FN_TIME_ADD:
		return "FN_TIME_ADD"
	case FN_TIME_DIFF:
		return "FN_TIME_DIFF"
	case FN_TIME_SUB:
		return "FN_TIME_SUB"
	case FN_TIME_TRUNC:
		return "FN_TIME_TRUNC"
	case FN_TIMESTAMP:
		return "FN_TIMESTAMP"
	case FN_TIMESTAMP_ADD:
		return "FN_TIMESTAMP_ADD"
	case FN_TIMESTAMP_DIFF:
		return "FN_TIMESTAMP_DIFF"
	case FN_TIMESTAMP_FROM_UNIX_MICROS:
		return "FN_TIMESTAMP_FROM_UNIX_MICROS"
	case FN_TIMESTAMP_FROM_UNIX_MILLIS:
		return "FN_TIMESTAMP_FROM_UNIX_MILLIS"
	case FN_TIMESTAMP_FROM_UNIX_SECONDS:
		return "FN_TIMESTAMP_FROM_UNIX_SECONDS"
	case FN_TIMESTAMP_MICROS:
		return "FN_TIMESTAMP_MICROS"
	case FN_TIMESTAMP_MILLIS:
		return "FN_TIMESTAMP_MILLIS"
	case FN_TIMESTAMP_SECONDS:
		return "FN_TIMESTAMP_SECONDS"
	case FN_TIMESTAMP_SUB:
		return "FN_TIMESTAMP_SUB"
	case FN_TIMESTAMP_TRUNC:
		return "FN_TIMESTAMP_TRUNC"
	case FN_TO_BASE32:
		return "FN_TO_BASE32"
	case FN_TO_BASE64:
		return "FN_TO_BASE64"
	case FN_TO_HEX:
		return "FN_TO_HEX"
	case FN_TO_JSON_STRING:
		return "FN_TO_JSON_STRING"
	case FN_TO_PROTO:
		return "FN_TO_PROTO"
	case FN_TRIM:
		return "FN_TRIM"
	case FN_TRUNC:
		return "FN_TRUNC"
	case FN_UNARY_MINUS:
		return "FN_UNARY_MINUS"
	case FN_UNIX_DATE:
		return "FN_UNIX_DATE"
	case FN_UNIX_SECONDS_FROM_TIMESTAMP:
		return "FN_UNIX_SECONDS_FROM_TIMESTAMP"
	case FN_UNIX_MILLIS_FROM_TIMESTAMP:
		return "FN_UNIX_MILLIS_FROM_TIMESTAMP"
	case FN_UNIX_MICROS_FROM_TIMESTAMP:
		return "FN_UNIX_MICROS_FROM_TIMESTAMP"
	case FN_UPPER:
		return "FN_UPPER"
	case FN_VAR_POP:
		return "FN_VAR_POP"
	case FN_VAR_SAMP:
		return "FN_VAR_SAMP"
	default:
		panic(int(f))
	}
}
