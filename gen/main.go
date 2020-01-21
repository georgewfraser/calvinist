package main

import (
	"os"
	"text/template"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
)

func main() {
	out, err := os.OpenFile("node.gen.go", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		panic(err)
	}
	defer out.Close()
	out.WriteString("\n")
	t := template.Must(template.New("file").Parse(fileTemplate))
	err = t.Execute(out, file)
	if err != nil {
		panic(err)
	}
}

type function0 struct {
	Return string
}

type function1 struct {
	X      meta.Type
	Return string
}

type function2 struct {
	X, Y   meta.Type
	Return string
}

type function3 struct {
	X, Y, Z meta.Type
	Return  string
}

type functionN struct {
	Type   meta.Type
	Return string
}

var file = struct {
	Function0     map[opt.Function]function0
	Function1Null map[opt.Function][]function1
	Function1     map[opt.Function][]function1
	Function2Null map[opt.Function][]function2
	Function2     map[opt.Function][]function2
	Function3     map[opt.Function][]function3
	FunctionN     map[opt.Function][]functionN
	EqTypes       map[meta.Type]string
}{
	Function0: map[opt.Function]function0{
		opt.FN_CURRENT_DATE:      {"return time.Date(frame.Now().Year(), frame.Now().Month(), frame.Now().Day(), 0, 0, 0, 0, time.UTC)"},
		opt.FN_CURRENT_TIMESTAMP: {"return frame.Now()"},
		opt.FN_RAND:              {"return frame.Rand().Float64()"},
	},
	Function1Null: map[opt.Function][]function1{
		opt.FN_IS_NULL: {
			{meta.INT64, "return x == nil"},
			{meta.BOOL, "return x == nil"},
			{meta.DOUBLE, "return x == nil"},
			{meta.STRING, "return x == nil"},
			{meta.BYTES, "return x == nil"},
			{meta.DATE, "return x == nil"},
			{meta.TIMESTAMP, "return x == nil"},
			{meta.ENUM, "return x == nil"},
			{meta.ARRAY, "return x == nil"},
			{meta.STRUCT, "return x == nil"},
			{meta.PROTO, "return x == nil"},
			{meta.NUMERIC, "return x == nil"}},
	},
	Function1: map[opt.Function][]function1{
		opt.FN_UNARY_MINUS: {
			{meta.INT64, "return -x"},
			{meta.DOUBLE, "return -x"},
			{meta.NUMERIC, "return new(big.Int).Neg(x)"}},

		opt.FN_BITWISE_NOT: {
			{meta.INT64, "return ^x"}},

		opt.FN_BIT_COUNT: {
			{meta.INT64, "return int64(bits.OnesCount64(uint64(x)))"}},

		opt.FN_NOT: {
			{meta.BOOL, "return !x"}},

		opt.FN_EXTRACT_DATE: {
			{meta.TIMESTAMP, "return extractDate(x)"}},

		opt.FN_DATE_FROM_UNIX_DATE: {
			{meta.INT64, "return time.Date(1970, 1, int(x + 1), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_SECONDS: {
			{meta.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MILLIS: {
			{meta.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MICROS: {
			{meta.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP_SECONDS: {
			{meta.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_MILLIS: {
			{meta.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_MICROS: {
			{meta.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP: {
			{meta.STRING, "t, err := parseTimestamp([]rune(x), time.UTC); if err != nil { panic(err) }; return t"}},

		opt.FN_UNIX_DATE: {
			{meta.DATE, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 86400000"}},

		opt.FN_UNIX_SECONDS_FROM_TIMESTAMP: {
			{meta.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 1000"}},

		opt.FN_UNIX_MILLIS_FROM_TIMESTAMP: {
			{meta.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds()"}},

		opt.FN_UNIX_MICROS_FROM_TIMESTAMP: {
			{meta.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Microseconds()"}},

		opt.FN_LOWER: {
			{meta.STRING, "return strings.ToLower(x)"}},

		opt.FN_UPPER: {
			{meta.STRING, "return strings.ToUpper(x)"}},

		opt.FN_LENGTH: {
			{meta.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TRIM: {
			{meta.STRING, "return strings.TrimSpace(x)"}},

		opt.FN_LTRIM: {
			{meta.STRING, "return strings.TrimLeftFunc(x, unicode.IsSpace)"}},

		opt.FN_RTRIM: {
			{meta.STRING, "return strings.TrimRightFunc(x, unicode.IsSpace)"}},

		opt.FN_BYTE_LENGTH: {
			{meta.STRING, "return int64(len(x))"}},

		opt.FN_CHAR_LENGTH: {
			{meta.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TO_BASE64: {
			{meta.BYTES, "return base64.StdEncoding.EncodeToString(x)"}},

		opt.FN_TO_HEX: {
			{meta.BYTES, "return hex.EncodeToString(x)"}},

		opt.FN_FROM_BASE64: {
			{meta.STRING, "bs, _ := base64.StdEncoding.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_FROM_HEX: {
			{meta.STRING, "bs, _ := hex.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_REVERSE: {
			{meta.STRING, "return reverse(x)"}},

		opt.FN_ABS: {
			{meta.INT64, "if x < 0 { return -x }; return x"},
			{meta.DOUBLE, "if x < 0 { return -x }; return x"},
			{meta.NUMERIC, "if x.Sign() < 0 { return new(big.Int).Neg(x) }; return x"}},

		opt.FN_SIGN: {
			{meta.INT64, "if x < 0 { return int64(-1) }; if x > 0 { return int64(1) }; return int64(0)"},
			{meta.DOUBLE, "if math.IsNaN(x) { return math.NaN() }; if x < 0 { return -1.0 }; if x > 0 { return 1.0 }; return 0.0"},
			{meta.NUMERIC, "switch x.Sign() { case -1: return big.NewInt(-1e9); case 1: return big.NewInt(1e9); default: return big.NewInt(0) }"}},

		opt.FN_IS_INF: {
			{meta.DOUBLE, "return math.IsInf(x, 0)"}},

		opt.FN_IS_NAN: {
			{meta.DOUBLE, "return math.IsNaN(x)"}},

		opt.FN_SQRT: {
			{meta.DOUBLE, "return math.Sqrt(x)"}},

		opt.FN_EXP: {
			{meta.DOUBLE, "return math.Exp(x)"}},

		opt.FN_LN: {
			{meta.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG: {
			{meta.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG10: {
			{meta.DOUBLE, "return math.Log10(x)"}},

		opt.FN_ROUND: {
			{meta.DOUBLE, "return math.Round(x)"},
			{meta.NUMERIC, "z, err := numericRound(x, 0, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{meta.DOUBLE, "return math.Trunc(x)"},
			{meta.NUMERIC, "z, err := numericRound(x, 0, false); if err != nil { panic(err) }; return z"}},

		opt.FN_CEIL: {
			{meta.DOUBLE, "return math.Ceil(x)"},
			{meta.NUMERIC, "z, err := numericCeil(x); if err != nil { panic(err) }; return z"}},

		opt.FN_FLOOR: {
			{meta.DOUBLE, "return math.Floor(x)"},
			{meta.NUMERIC, "z, err := numericFloor(x); if err != nil { panic(err) }; return z"}},

		opt.FN_COS: {
			{meta.DOUBLE, "return math.Cos(x)"}},

		opt.FN_COSH: {
			{meta.DOUBLE, "return math.Cosh(x)"}},

		opt.FN_ACOS: {
			{meta.DOUBLE, "return math.Acos(x)"}},

		opt.FN_ACOSH: {
			{meta.DOUBLE, "return math.Acosh(x)"}},

		opt.FN_SIN: {
			{meta.DOUBLE, "return math.Sin(x)"}},

		opt.FN_SINH: {
			{meta.DOUBLE, "return math.Sinh(x)"}},

		opt.FN_ASIN: {
			{meta.DOUBLE, "return math.Asin(x)"}},

		opt.FN_ASINH: {
			{meta.DOUBLE, "return math.Asinh(x)"}},

		opt.FN_TAN: {
			{meta.DOUBLE, "return math.Tan(x)"}},

		opt.FN_TANH: {
			{meta.DOUBLE, "return math.Tanh(x)"}},

		opt.FN_ATAN: {
			{meta.DOUBLE, "return math.Atan(x)"}},

		opt.FN_ATANH: {
			{meta.DOUBLE, "return math.Atanh(x)"}},
	},
	Function2: map[opt.Function][]function2{
		opt.FN_ADD: {
			{meta.INT64, meta.INT64, "return x + y"},
			{meta.DOUBLE, meta.DOUBLE, "return x + y"},
			{meta.NUMERIC, meta.NUMERIC, "return new(big.Int).Add(x, y)"}},

		opt.FN_SUBTRACT: {
			{meta.INT64, meta.INT64, "return x - y"},
			{meta.DOUBLE, meta.DOUBLE, "return x - y"},
			{meta.NUMERIC, meta.NUMERIC, "return new(big.Int).Sub(x, y)"}},

		opt.FN_DIVIDE: {
			{meta.DOUBLE, meta.DOUBLE, "return x / y"},
			{meta.NUMERIC, meta.NUMERIC, "z, err := numericDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MULTIPLY: {
			{meta.INT64, meta.INT64, "return x * y"},
			{meta.DOUBLE, meta.DOUBLE, "return x * y"},
			{meta.NUMERIC, meta.NUMERIC, "z, err := numericMul(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_BITWISE_OR: {
			{meta.INT64, meta.INT64, "return x | y"}},

		opt.FN_BITWISE_XOR: {
			{meta.INT64, meta.INT64, "return x ^ y"}},

		opt.FN_BITWISE_AND: {
			{meta.INT64, meta.INT64, "return x & y"}},

		opt.FN_EQUAL: {
			{meta.INT64, meta.INT64, "return x == y"},
			{meta.BOOL, meta.BOOL, "return x == y"},
			{meta.DOUBLE, meta.DOUBLE, "return x == y"},
			{meta.STRING, meta.STRING, "return x == y"},
			{meta.BYTES, meta.BYTES, "return bytes.Equal(x, y)"},
			{meta.DATE, meta.DATE, "return x.Equal(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return x.Equal(y)"},
			{meta.ENUM, meta.ENUM, "return x == y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) == 0"}},

		opt.FN_NOT_EQUAL: {
			{meta.INT64, meta.INT64, "return x != y"},
			{meta.BOOL, meta.BOOL, "return x != y"},
			{meta.DOUBLE, meta.DOUBLE, "return x != y"},
			{meta.STRING, meta.STRING, "return x != y"},
			{meta.BYTES, meta.BYTES, "return !bytes.Equal(x, y)"},
			{meta.DATE, meta.DATE, "return !x.Equal(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return !x.Equal(y)"},
			{meta.ENUM, meta.ENUM, "return x != y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) != 0"}},

		opt.FN_LESS: {
			{meta.INT64, meta.INT64, "return x < y"},
			{meta.BOOL, meta.BOOL, "return !x && y"},
			{meta.DOUBLE, meta.DOUBLE, "return x < y"},
			{meta.STRING, meta.STRING, "return x < y"},
			{meta.BYTES, meta.BYTES, "return bytes.Compare(x, y) < 0"},
			{meta.DATE, meta.DATE, "return x.Before(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return x.Before(y)"},
			{meta.ENUM, meta.ENUM, "return x < y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) < 0"}},

		opt.FN_LESS_OR_EQUAL: {
			{meta.INT64, meta.INT64, "return x <= y"},
			{meta.BOOL, meta.BOOL, "return !x || y"},
			{meta.DOUBLE, meta.DOUBLE, "return x <= y"},
			{meta.STRING, meta.STRING, "return x <= y"},
			{meta.BYTES, meta.BYTES, "return bytes.Compare(x, y) <= 0"},
			{meta.DATE, meta.DATE, "return x.Before(y) || x.Equal(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return x.Before(y) || x.Equal(y)"},
			{meta.ENUM, meta.ENUM, "return x <= y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) <= 0"}},

		opt.FN_GREATER_OR_EQUAL: {
			{meta.INT64, meta.INT64, "return x >= y"},
			{meta.BOOL, meta.BOOL, "return x || !y"},
			{meta.DOUBLE, meta.DOUBLE, "return x >= y"},
			{meta.STRING, meta.STRING, "return x >= y"},
			{meta.BYTES, meta.BYTES, "return bytes.Compare(x, y) >= 0"},
			{meta.DATE, meta.DATE, "return x.After(y) || x.Equal(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return x.After(y) || x.Equal(y)"},
			{meta.ENUM, meta.ENUM, "return x >= y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) >= 0"}},

		opt.FN_GREATER: {
			{meta.INT64, meta.INT64, "return x > y"},
			{meta.BOOL, meta.BOOL, "return x && !y"},
			{meta.DOUBLE, meta.DOUBLE, "return x > y"},
			{meta.STRING, meta.STRING, "return x > y"},
			{meta.BYTES, meta.BYTES, "return bytes.Compare(x, y) > 0"},
			{meta.DATE, meta.DATE, "return x.After(y)"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "return x.After(y)"},
			{meta.ENUM, meta.ENUM, "return x > y"},
			{meta.NUMERIC, meta.NUMERIC, "return x.Cmp(y) > 0"}},

		opt.FN_POW: {
			{meta.DOUBLE, meta.DOUBLE, "return math.Pow(x, y)"},
			{meta.NUMERIC, meta.NUMERIC, "z, err := numericPow(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_LOG: {
			{meta.DOUBLE, meta.DOUBLE, "return logb(x, y)"}},

		opt.FN_DIV: {
			{meta.INT64, meta.INT64, "return x / y"},
			{meta.NUMERIC, meta.NUMERIC, "z, err := numericIntDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MOD: {
			{meta.INT64, meta.INT64, "return x % y"},
			{meta.NUMERIC, meta.NUMERIC, "z, err := numericMod(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_ATAN2: {
			{meta.DOUBLE, meta.DOUBLE, "return math.Atan2(x, y)"}},

		opt.FN_BITWISE_LEFT_SHIFT: {
			{meta.INT64, meta.INT64, "return x << y"}},

		opt.FN_BITWISE_RIGHT_SHIFT: {
			{meta.INT64, meta.INT64, "return x >> y"}},

		opt.FN_LIKE: {
			{meta.STRING, meta.STRING, "return like(x, y)"}},

		opt.FN_EXTRACT: {
			{meta.DATE, meta.ENUM, "return extractTimestampPart(x, y)"},
			{meta.TIMESTAMP, meta.ENUM, "return extractTimestampPart(x, y)"}},

		opt.FN_DATE_TRUNC: {
			{meta.DATE, meta.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP_TRUNC: {
			{meta.TIMESTAMP, meta.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP: {
			{meta.STRING, meta.STRING, "zone, err := time.LoadLocation(y); if err != nil { panic(err) }; t, err := parseTimestamp([]rune(x), zone); if err != nil { panic(err) }; return t"}},

		opt.FN_STRPOS: {
			{meta.STRING, meta.STRING, "return int64(strings.Index(x, y)) + 1"}},

		opt.FN_STARTS_WITH: {
			{meta.STRING, meta.STRING, "return strings.HasPrefix(x, y)"}},

		opt.FN_ENDS_WITH: {
			{meta.STRING, meta.STRING, "return strings.HasSuffix(x, y)"}},

		opt.FN_SUBSTR: {
			{meta.STRING, meta.INT64, "return substr2(x, y)"}},

		opt.FN_TRIM: {
			{meta.STRING, meta.STRING, "return strings.Trim(x, y)"}},

		opt.FN_LTRIM: {
			{meta.STRING, meta.STRING, "return strings.TrimLeft(x, y)"}},

		opt.FN_RTRIM: {
			{meta.STRING, meta.STRING, "return strings.TrimRight(x, y)"}},

		opt.FN_REGEXP_EXTRACT: {
			{meta.STRING, meta.STRING, "match, isNull := regexpExtract(x, y); if isNull { return nil }; return match"}},

		opt.FN_REGEXP_EXTRACT_ALL: {
			{meta.STRING, meta.STRING, "return regexpExtractAll(x, y)"}},

		opt.FN_SPLIT: {
			{meta.STRING, meta.STRING, "return strings.Split(x, y)"}},

		opt.FN_REGEXP_CONTAINS: {
			{meta.STRING, meta.STRING, "return regexp.MustCompile(y).MatchString(x)"}},

		opt.FN_LPAD: {
			{meta.STRING, meta.INT64, "return leftPad(x, y, \" \")"}},

		opt.FN_RPAD: {
			{meta.STRING, meta.INT64, "return rightPad(x, y, \" \")"}},

		opt.FN_REPEAT: {
			{meta.STRING, meta.INT64, "return strings.Repeat(x, int(y))"}},

		opt.FN_ROUND: {
			{meta.DOUBLE, meta.INT64, "return math.Round(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{meta.NUMERIC, meta.INT64, "z, err := numericRound(x, y, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{meta.DOUBLE, meta.INT64, "return math.Trunc(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{meta.NUMERIC, meta.INT64, "z, err := numericRound(x, y, false); if err != nil { panic(err) }; return z"}},
	},
	Function2Null: map[opt.Function][]function2{
		opt.FN_IFNULL: {
			{meta.INT64, meta.INT64, "if x != nil { return x } else { return y }"},
			{meta.BOOL, meta.BOOL, "if x != nil { return x } else { return y }"},
			{meta.DOUBLE, meta.DOUBLE, "if x != nil { return x } else { return y }"},
			{meta.STRING, meta.STRING, "if x != nil { return x } else { return y }"},
			{meta.BYTES, meta.BYTES, "if x != nil { return x } else { return y }"},
			{meta.DATE, meta.DATE, "if x != nil { return x } else { return y }"},
			{meta.TIMESTAMP, meta.TIMESTAMP, "if x != nil { return x } else { return y }"},
			{meta.ENUM, meta.ENUM, "if x != nil { return x } else { return y }"},
			{meta.ARRAY, meta.ARRAY, "if x != nil { return x } else { return y }"},
			{meta.STRUCT, meta.STRUCT, "if x != nil { return x } else { return y }"},
			{meta.PROTO, meta.PROTO, "if x != nil { return x } else { return y }"},
			{meta.NUMERIC, meta.NUMERIC, "if x != nil { return x } else { return y }"}},
	},
	Function3: map[opt.Function][]function3{
		opt.FN_BETWEEN: {
			{meta.INT64, meta.INT64, meta.INT64, "return y <= x && x <= z"},
			{meta.BOOL, meta.BOOL, meta.BOOL, "return y == x || x == z"},
			{meta.DOUBLE, meta.DOUBLE, meta.DOUBLE, "return y <= x && x <= z"},
			{meta.STRING, meta.STRING, meta.STRING, "return y <= x && x <= z"},
			{meta.BYTES, meta.BYTES, meta.BYTES, "return bytes.Compare(y, x) <= 0 && bytes.Compare(x, z) <= 0"},
			{meta.DATE, meta.DATE, meta.DATE, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{meta.TIMESTAMP, meta.TIMESTAMP, meta.TIMESTAMP, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{meta.ENUM, meta.ENUM, meta.ENUM, "return y <= x && x <= z"},
			{meta.NUMERIC, meta.NUMERIC, meta.NUMERIC, "return y.Cmp(x) <= 0 && x.Cmp(z) <= 0"}},

		opt.FN_DATE_ADD: {
			{meta.DATE, meta.INT64, meta.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_TIMESTAMP_ADD: {
			{meta.TIMESTAMP, meta.INT64, meta.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_DATE_SUB: {
			{meta.DATE, meta.INT64, meta.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_TIMESTAMP_SUB: {
			{meta.TIMESTAMP, meta.INT64, meta.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_DATE_DIFF: {
			{meta.DATE, meta.DATE, meta.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_TIMESTAMP_DIFF: {
			{meta.TIMESTAMP, meta.TIMESTAMP, meta.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_DATE: {
			{meta.INT64, meta.INT64, meta.INT64, "return time.Date(int(x), time.Month(y), int(z), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_SUBSTR: {
			{meta.STRING, meta.INT64, meta.INT64, "return substr3(x, y, z)"}},

		opt.FN_REPLACE: {
			{meta.STRING, meta.STRING, meta.STRING, "return strings.Replace(x, y, z, -1)"}},

		opt.FN_REGEXP_REPLACE: {
			{meta.STRING, meta.STRING, meta.STRING, "return regexpReplace(x, y, z)"}},

		opt.FN_LPAD: {
			{meta.STRING, meta.INT64, meta.STRING, "return leftPad(x, y, z)"}},

		opt.FN_RPAD: {
			{meta.STRING, meta.INT64, meta.STRING, "return rightPad(x, y, z)"}},

		opt.FN_IF: {
			{meta.BOOL, meta.INT64, meta.INT64, "if x { return y } else { return z }"},
			{meta.BOOL, meta.BOOL, meta.BOOL, "if x { return y } else { return z }"},
			{meta.BOOL, meta.DOUBLE, meta.DOUBLE, "if x { return y } else { return z }"},
			{meta.BOOL, meta.STRING, meta.STRING, "if x { return y } else { return z }"},
			{meta.BOOL, meta.BYTES, meta.BYTES, "if x { return y } else { return z }"},
			{meta.BOOL, meta.DATE, meta.DATE, "if x { return y } else { return z }"},
			{meta.BOOL, meta.TIMESTAMP, meta.TIMESTAMP, "if x { return y } else { return z }"},
			{meta.BOOL, meta.ENUM, meta.ENUM, "if x { return y } else { return z }"},
			{meta.BOOL, meta.ARRAY, meta.ARRAY, "if x { return y } else { return z }"},
			{meta.BOOL, meta.STRUCT, meta.STRUCT, "if x { return y } else { return z }"},
			{meta.BOOL, meta.PROTO, meta.PROTO, "if x { return y } else { return z }"},
			{meta.BOOL, meta.NUMERIC, meta.NUMERIC, "if x { return y } else { return z }"}},
	},
	FunctionN: map[opt.Function][]functionN{
		opt.FN_IN: {
			{meta.INT64, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{meta.BOOL, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{meta.DOUBLE, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{meta.STRING, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{meta.BYTES, "for i := 1; i < len(args); i++ { if bytes.Equal(args[0], args[i]) { return true } }; return false"},
			{meta.DATE, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{meta.TIMESTAMP, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{meta.ENUM, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{meta.NUMERIC, "for i := 1; i < len(args); i++ { if args[0].Cmp(args[i]) == 0 { return true } }; return false"}},

		opt.FN_AND: {
			{meta.BOOL, "for _, x := range args { if !x { return false } }; return true"}},

		opt.FN_OR: {
			{meta.BOOL, "for _, x := range args { if x { return true } }; return false"}},

		opt.FN_CONCAT: {
			{meta.STRING, "var s strings.Builder; for _, x := range args { s.WriteString(x) }; return s.String()"}},

		opt.FN_GREATEST: {
			{meta.INT64, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{meta.BOOL, "greatest := args[0]; for _, x := range args[1:] { if !greatest { greatest = x } }; return greatest"},
			{meta.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{meta.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{meta.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{meta.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{meta.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{meta.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{meta.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) > 0 { greatest = x } }; return greatest"}},

		opt.FN_LEAST: {
			{meta.INT64, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{meta.BOOL, "greatest := args[0]; for _, x := range args[1:] { if greatest { greatest = x } }; return greatest"},
			{meta.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{meta.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{meta.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{meta.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{meta.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{meta.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{meta.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) < 0 { greatest = x } }; return greatest"}},
	},
	EqTypes: map[meta.Type]string{
		meta.INT64:     "x == y",
		meta.BOOL:      "x == y",
		meta.DOUBLE:    "x == y",
		meta.STRING:    "x == y",
		meta.BYTES:     "bytes.Compare(x, y) == 0",
		meta.DATE:      "x == y",
		meta.TIMESTAMP: "x == y",
		meta.ENUM:      "x == y",
		meta.NUMERIC:   "x == y",
	},
}

const fileTemplate = `// Code generated by ./gen; DO NOT EDIT.
package exec 

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"math"
	"math/big"
	"math/bits"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/georgewfraser/calvinist/meta"
	"github.com/georgewfraser/calvinist/opt"
)

// 0-argument functions
{{range $function, $signature := $.Function0}}
func (node Call) {{$function}}(frame Frame) interface{} {
	{{$signature.Return}}
}
{{end}}

// 1-argument functions
{{range $function, $signatures := $.Function1}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}(frame Frame) interface{} {
	xOrNil := node.Args[0].Execute(frame)
	if xOrNil == nil {
		return nil
	}
	x := xOrNil.({{$signature.X.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// 1-argument null functions
{{range $function, $signatures := $.Function1Null}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}(frame Frame) interface{} {
	x := node.Args[0].Execute(frame)
	{{$signature.Return}}
}
{{end}}
{{end}}

// 2-argument functions 
{{range $function, $signatures := $.Function2}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}_{{$signature.Y}}(frame Frame) interface{} {
	xOrNil, yOrNil := node.Args[0].Execute(frame), node.Args[1].Execute(frame)
	if xOrNil == nil || yOrNil == nil {
		return nil
	}
	x, y := xOrNil.({{$signature.X.Name}}), yOrNil.({{$signature.Y.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// 2-argument null functions
{{range $function, $signatures := $.Function2Null}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}_{{$signature.Y}}(frame Frame) interface{} {
	x, y := node.Args[0].Execute(frame), node.Args[1].Execute(frame)
	{{$signature.Return}}
}
{{end}}
{{end}}

// 3-argument functions 
{{range $function, $signatures := $.Function3}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}_{{$signature.Y}}_{{$signature.Z}}(frame Frame) interface{} {
	xOrNil, yOrNil, zOrNil := node.Args[0].Execute(frame), node.Args[1].Execute(frame), node.Args[2].Execute(frame)
	if xOrNil == nil || yOrNil == nil || zOrNil == nil {
		return nil
	}
	x, y, z := xOrNil.({{$signature.X.Name}}), yOrNil.({{$signature.Y.Name}}), zOrNil.({{$signature.Z.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// N-argument functions 
{{range $function, $signatures := $.FunctionN}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.Type}}N(frame Frame) interface{} {
	args := make([]{{$signature.Type.Name}}, len(node.Args))
	returnNil := false
	for i, node := range node.Args {
		eval := node.Execute(frame)
		if eval == nil {
			returnNil = true
		} else {
			args[i] = eval.({{$signature.Type.Name}})
		}
	}
	if returnNil {
		return nil
	}
	{{$signature.Return}}
}
{{end}}
{{end}}

// Dispatch function
func (node Call) Execute(frame Frame) interface{} {
	switch len(node.Args) {
	case 0:
		switch node.Function {
			// 0-argument functions
			{{range $function, $signature := $.Function0 -}} 
			case opt.{{$function}}:
				return node.{{$function}}(frame)
			{{end -}}
		}
	case 1:
		switch node.Function {
			// 1-argument functions
			{{range $function, $signatures := $.Function1 -}} 
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case meta.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 1-argument null functions
			{{range $function, $signatures := $.Function1Null -}} 
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case meta.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
		}
	case 2:
		switch node.Function {
			// 2-argument functions
			{{range $function, $signatures := $.Function2 -}}
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case meta.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 2-argument null functions
			{{range $function, $signatures := $.Function2Null -}}
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case meta.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
		}
	case 3:
		switch node.Function {
			// 3-argument functions
			{{range $function, $signatures := $.Function3 -}}
			case opt.{{$function}}:
				switch node.Types[1] {
				{{range $index, $signature := $signatures -}}
				case meta.{{$signature.Y}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}_{{$signature.Z}}(frame)
				{{end -}}
				default: panic(node.Types[1])
				}
			{{end -}}
		}
	}
	switch node.Function {
		// N-argument functions
		{{range $function, $signatures := $.FunctionN -}}
		case opt.{{$function}}:
			switch node.Types[0] {
			{{range $index, $signature := $signatures -}}
			case meta.{{$signature.Type}}: return node.{{$function}}_{{$signature.Type}}N(frame)
			{{end -}}
			default: panic(node.Types[0])
			}
		{{end -}}
		// Special cases
		case opt.FN_CASE_NO_VALUE: 
			return node.CASE_NO_VALUE(frame)
		case opt.FN_CASE_WITH_VALUE: 
			switch node.Types[0] {
			{{range $type, $eq := $.EqTypes -}}
			case meta.{{$type}}:
				return node.CASE_WITH_VALUE_{{$type}}(frame)
			{{end -}}
			default: 
				panic(node.Types[0])
			}
		case opt.FN_COALESCE:
			return node.COALESCE(frame)
	}
	panic(node.Function)
}

{{range $type, $eq := $.EqTypes -}}
func (node Call) CASE_WITH_VALUE_{{$type}}(frame Frame) interface{} {
	xOrNil := node.Args[0].Execute(frame)
	if xOrNil == nil {
		return node.Args[len(node.Args)-1].Execute(frame)
	}
	x := xOrNil.({{$type.Name}})
	for i := 1; i < len(node.Args)-1; i += 2 {
		yOrNil := node.Args[i].Execute(frame)
		if yOrNil == nil {
			continue
		}
		y := yOrNil.({{$type.Name}})
		if {{$eq}} {
			return node.Args[i+1].Execute(frame)
		}
	}
	return node.Args[len(node.Args)-1].Execute(frame)
}
{{end -}}
`
