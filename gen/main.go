package main

import (
	"os"
	"text/template"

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
	X      opt.Type
	Return string
}

type function2 struct {
	X, Y   opt.Type
	Return string
}

type function3 struct {
	X, Y, Z opt.Type
	Return  string
}

type functionN struct {
	Type   opt.Type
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
	EqTypes       map[opt.Type]string
}{
	Function0: map[opt.Function]function0{
		opt.FN_CURRENT_DATE:      {"return time.Date(frame.Now().Year(), frame.Now().Month(), frame.Now().Day(), 0, 0, 0, 0, time.UTC)"},
		opt.FN_CURRENT_TIMESTAMP: {"return frame.Now()"},
		opt.FN_RAND:              {"return frame.Rand().Float64()"},
	},
	Function1Null: map[opt.Function][]function1{
		opt.FN_IS_NULL: {
			{opt.INT64, "return x == nil"},
			{opt.BOOL, "return x == nil"},
			{opt.DOUBLE, "return x == nil"},
			{opt.STRING, "return x == nil"},
			{opt.BYTES, "return x == nil"},
			{opt.DATE, "return x == nil"},
			{opt.TIMESTAMP, "return x == nil"},
			{opt.ENUM, "return x == nil"},
			{opt.ARRAY, "return x == nil"},
			{opt.STRUCT, "return x == nil"},
			{opt.PROTO, "return x == nil"},
			{opt.NUMERIC, "return x == nil"}},
	},
	Function1: map[opt.Function][]function1{
		opt.FN_UNARY_MINUS: {
			{opt.INT64, "return -x"},
			{opt.DOUBLE, "return -x"},
			{opt.NUMERIC, "return new(big.Int).Neg(x)"}},

		opt.FN_BITWISE_NOT: {
			{opt.INT64, "return ^x"}},

		opt.FN_BIT_COUNT: {
			{opt.INT64, "return int64(bits.OnesCount64(uint64(x)))"}},

		opt.FN_NOT: {
			{opt.BOOL, "return !x"}},

		opt.FN_EXTRACT_DATE: {
			{opt.TIMESTAMP, "return extractDate(x)"}},

		opt.FN_DATE_FROM_UNIX_DATE: {
			{opt.INT64, "return time.Date(1970, 1, int(x + 1), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_SECONDS: {
			{opt.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MILLIS: {
			{opt.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MICROS: {
			{opt.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP_SECONDS: {
			{opt.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_MILLIS: {
			{opt.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_MICROS: {
			{opt.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP: {
			{opt.STRING, "t, err := parseTimestamp([]rune(x), time.UTC); if err != nil { panic(err) }; return t"}},

		opt.FN_UNIX_DATE: {
			{opt.DATE, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 86400000"}},

		opt.FN_UNIX_SECONDS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 1000"}},

		opt.FN_UNIX_MILLIS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds()"}},

		opt.FN_UNIX_MICROS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Microseconds()"}},

		opt.FN_LOWER: {
			{opt.STRING, "return strings.ToLower(x)"}},

		opt.FN_UPPER: {
			{opt.STRING, "return strings.ToUpper(x)"}},

		opt.FN_LENGTH: {
			{opt.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TRIM: {
			{opt.STRING, "return strings.TrimSpace(x)"}},

		opt.FN_LTRIM: {
			{opt.STRING, "return strings.TrimLeftFunc(x, unicode.IsSpace)"}},

		opt.FN_RTRIM: {
			{opt.STRING, "return strings.TrimRightFunc(x, unicode.IsSpace)"}},

		opt.FN_BYTE_LENGTH: {
			{opt.STRING, "return int64(len(x))"}},

		opt.FN_CHAR_LENGTH: {
			{opt.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TO_BASE64: {
			{opt.BYTES, "return base64.StdEncoding.EncodeToString(x)"}},

		opt.FN_TO_HEX: {
			{opt.BYTES, "return hex.EncodeToString(x)"}},

		opt.FN_FROM_BASE64: {
			{opt.STRING, "bs, _ := base64.StdEncoding.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_FROM_HEX: {
			{opt.STRING, "bs, _ := hex.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_REVERSE: {
			{opt.STRING, "return reverse(x)"}},

		opt.FN_ABS: {
			{opt.INT64, "if x < 0 { return -x }; return x"},
			{opt.DOUBLE, "if x < 0 { return -x }; return x"},
			{opt.NUMERIC, "if x.Sign() < 0 { return new(big.Int).Neg(x) }; return x"}},

		opt.FN_SIGN: {
			{opt.INT64, "if x < 0 { return int64(-1) }; if x > 0 { return int64(1) }; return int64(0)"},
			{opt.DOUBLE, "if math.IsNaN(x) { return math.NaN() }; if x < 0 { return -1.0 }; if x > 0 { return 1.0 }; return 0.0"},
			{opt.NUMERIC, "switch x.Sign() { case -1: return big.NewInt(-1e9); case 1: return big.NewInt(1e9); default: return big.NewInt(0) }"}},

		opt.FN_IS_INF: {
			{opt.DOUBLE, "return math.IsInf(x, 0)"}},

		opt.FN_IS_NAN: {
			{opt.DOUBLE, "return math.IsNaN(x)"}},

		opt.FN_SQRT: {
			{opt.DOUBLE, "return math.Sqrt(x)"}},

		opt.FN_EXP: {
			{opt.DOUBLE, "return math.Exp(x)"}},

		opt.FN_LN: {
			{opt.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG: {
			{opt.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG10: {
			{opt.DOUBLE, "return math.Log10(x)"}},

		opt.FN_ROUND: {
			{opt.DOUBLE, "return math.Round(x)"},
			{opt.NUMERIC, "z, err := numericRound(x, 0, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{opt.DOUBLE, "return math.Trunc(x)"},
			{opt.NUMERIC, "z, err := numericRound(x, 0, false); if err != nil { panic(err) }; return z"}},

		opt.FN_CEIL: {
			{opt.DOUBLE, "return math.Ceil(x)"},
			{opt.NUMERIC, "z, err := numericCeil(x); if err != nil { panic(err) }; return z"}},

		opt.FN_FLOOR: {
			{opt.DOUBLE, "return math.Floor(x)"},
			{opt.NUMERIC, "z, err := numericFloor(x); if err != nil { panic(err) }; return z"}},

		opt.FN_COS: {
			{opt.DOUBLE, "return math.Cos(x)"}},

		opt.FN_COSH: {
			{opt.DOUBLE, "return math.Cosh(x)"}},

		opt.FN_ACOS: {
			{opt.DOUBLE, "return math.Acos(x)"}},

		opt.FN_ACOSH: {
			{opt.DOUBLE, "return math.Acosh(x)"}},

		opt.FN_SIN: {
			{opt.DOUBLE, "return math.Sin(x)"}},

		opt.FN_SINH: {
			{opt.DOUBLE, "return math.Sinh(x)"}},

		opt.FN_ASIN: {
			{opt.DOUBLE, "return math.Asin(x)"}},

		opt.FN_ASINH: {
			{opt.DOUBLE, "return math.Asinh(x)"}},

		opt.FN_TAN: {
			{opt.DOUBLE, "return math.Tan(x)"}},

		opt.FN_TANH: {
			{opt.DOUBLE, "return math.Tanh(x)"}},

		opt.FN_ATAN: {
			{opt.DOUBLE, "return math.Atan(x)"}},

		opt.FN_ATANH: {
			{opt.DOUBLE, "return math.Atanh(x)"}},
	},
	Function2: map[opt.Function][]function2{
		opt.FN_ADD: {
			{opt.INT64, opt.INT64, "return x + y"},
			{opt.DOUBLE, opt.DOUBLE, "return x + y"},
			{opt.NUMERIC, opt.NUMERIC, "return new(big.Int).Add(x, y)"}},

		opt.FN_SUBTRACT: {
			{opt.INT64, opt.INT64, "return x - y"},
			{opt.DOUBLE, opt.DOUBLE, "return x - y"},
			{opt.NUMERIC, opt.NUMERIC, "return new(big.Int).Sub(x, y)"}},

		opt.FN_DIVIDE: {
			{opt.DOUBLE, opt.DOUBLE, "return x / y"},
			{opt.NUMERIC, opt.NUMERIC, "z, err := numericDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MULTIPLY: {
			{opt.INT64, opt.INT64, "return x * y"},
			{opt.DOUBLE, opt.DOUBLE, "return x * y"},
			{opt.NUMERIC, opt.NUMERIC, "z, err := numericMul(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_BITWISE_OR: {
			{opt.INT64, opt.INT64, "return x | y"}},

		opt.FN_BITWISE_XOR: {
			{opt.INT64, opt.INT64, "return x ^ y"}},

		opt.FN_BITWISE_AND: {
			{opt.INT64, opt.INT64, "return x & y"}},

		opt.FN_EQUAL: {
			{opt.INT64, opt.INT64, "return x == y"},
			{opt.BOOL, opt.BOOL, "return x == y"},
			{opt.DOUBLE, opt.DOUBLE, "return x == y"},
			{opt.STRING, opt.STRING, "return x == y"},
			{opt.BYTES, opt.BYTES, "return bytes.Equal(x, y)"},
			{opt.DATE, opt.DATE, "return x.Equal(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return x.Equal(y)"},
			{opt.ENUM, opt.ENUM, "return x == y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) == 0"}},

		opt.FN_NOT_EQUAL: {
			{opt.INT64, opt.INT64, "return x != y"},
			{opt.BOOL, opt.BOOL, "return x != y"},
			{opt.DOUBLE, opt.DOUBLE, "return x != y"},
			{opt.STRING, opt.STRING, "return x != y"},
			{opt.BYTES, opt.BYTES, "return !bytes.Equal(x, y)"},
			{opt.DATE, opt.DATE, "return !x.Equal(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return !x.Equal(y)"},
			{opt.ENUM, opt.ENUM, "return x != y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) != 0"}},

		opt.FN_LESS: {
			{opt.INT64, opt.INT64, "return x < y"},
			{opt.BOOL, opt.BOOL, "return !x && y"},
			{opt.DOUBLE, opt.DOUBLE, "return x < y"},
			{opt.STRING, opt.STRING, "return x < y"},
			{opt.BYTES, opt.BYTES, "return bytes.Compare(x, y) < 0"},
			{opt.DATE, opt.DATE, "return x.Before(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return x.Before(y)"},
			{opt.ENUM, opt.ENUM, "return x < y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) < 0"}},

		opt.FN_LESS_OR_EQUAL: {
			{opt.INT64, opt.INT64, "return x <= y"},
			{opt.BOOL, opt.BOOL, "return !x || y"},
			{opt.DOUBLE, opt.DOUBLE, "return x <= y"},
			{opt.STRING, opt.STRING, "return x <= y"},
			{opt.BYTES, opt.BYTES, "return bytes.Compare(x, y) <= 0"},
			{opt.DATE, opt.DATE, "return x.Before(y) || x.Equal(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return x.Before(y) || x.Equal(y)"},
			{opt.ENUM, opt.ENUM, "return x <= y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) <= 0"}},

		opt.FN_GREATER_OR_EQUAL: {
			{opt.INT64, opt.INT64, "return x >= y"},
			{opt.BOOL, opt.BOOL, "return x || !y"},
			{opt.DOUBLE, opt.DOUBLE, "return x >= y"},
			{opt.STRING, opt.STRING, "return x >= y"},
			{opt.BYTES, opt.BYTES, "return bytes.Compare(x, y) >= 0"},
			{opt.DATE, opt.DATE, "return x.After(y) || x.Equal(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return x.After(y) || x.Equal(y)"},
			{opt.ENUM, opt.ENUM, "return x >= y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) >= 0"}},

		opt.FN_GREATER: {
			{opt.INT64, opt.INT64, "return x > y"},
			{opt.BOOL, opt.BOOL, "return x && !y"},
			{opt.DOUBLE, opt.DOUBLE, "return x > y"},
			{opt.STRING, opt.STRING, "return x > y"},
			{opt.BYTES, opt.BYTES, "return bytes.Compare(x, y) > 0"},
			{opt.DATE, opt.DATE, "return x.After(y)"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "return x.After(y)"},
			{opt.ENUM, opt.ENUM, "return x > y"},
			{opt.NUMERIC, opt.NUMERIC, "return x.Cmp(y) > 0"}},

		opt.FN_POW: {
			{opt.DOUBLE, opt.DOUBLE, "return math.Pow(x, y)"},
			{opt.NUMERIC, opt.NUMERIC, "z, err := numericPow(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_LOG: {
			{opt.DOUBLE, opt.DOUBLE, "return logb(x, y)"}},

		opt.FN_DIV: {
			{opt.INT64, opt.INT64, "return x / y"},
			{opt.NUMERIC, opt.NUMERIC, "z, err := numericIntDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MOD: {
			{opt.INT64, opt.INT64, "return x % y"},
			{opt.NUMERIC, opt.NUMERIC, "z, err := numericMod(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_ATAN2: {
			{opt.DOUBLE, opt.DOUBLE, "return math.Atan2(x, y)"}},

		opt.FN_BITWISE_LEFT_SHIFT: {
			{opt.INT64, opt.INT64, "return x << y"}},

		opt.FN_BITWISE_RIGHT_SHIFT: {
			{opt.INT64, opt.INT64, "return x >> y"}},

		opt.FN_LIKE: {
			{opt.STRING, opt.STRING, "return like(x, y)"}},

		opt.FN_EXTRACT: {
			{opt.DATE, opt.ENUM, "return extractTimestampPart(x, y)"},
			{opt.TIMESTAMP, opt.ENUM, "return extractTimestampPart(x, y)"}},

		opt.FN_DATE_TRUNC: {
			{opt.DATE, opt.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP_TRUNC: {
			{opt.TIMESTAMP, opt.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP: {
			{opt.STRING, opt.STRING, "zone, err := time.LoadLocation(y); if err != nil { panic(err) }; t, err := parseTimestamp([]rune(x), zone); if err != nil { panic(err) }; return t"}},

		opt.FN_STRPOS: {
			{opt.STRING, opt.STRING, "return int64(strings.Index(x, y)) + 1"}},

		opt.FN_STARTS_WITH: {
			{opt.STRING, opt.STRING, "return strings.HasPrefix(x, y)"}},

		opt.FN_ENDS_WITH: {
			{opt.STRING, opt.STRING, "return strings.HasSuffix(x, y)"}},

		opt.FN_SUBSTR: {
			{opt.STRING, opt.INT64, "return substr2(x, y)"}},

		opt.FN_TRIM: {
			{opt.STRING, opt.STRING, "return strings.Trim(x, y)"}},

		opt.FN_LTRIM: {
			{opt.STRING, opt.STRING, "return strings.TrimLeft(x, y)"}},

		opt.FN_RTRIM: {
			{opt.STRING, opt.STRING, "return strings.TrimRight(x, y)"}},

		opt.FN_REGEXP_EXTRACT: {
			{opt.STRING, opt.STRING, "match, isNull := regexpExtract(x, y); if isNull { return nil }; return match"}},

		opt.FN_REGEXP_EXTRACT_ALL: {
			{opt.STRING, opt.STRING, "return regexpExtractAll(x, y)"}},

		opt.FN_SPLIT: {
			{opt.STRING, opt.STRING, "return strings.Split(x, y)"}},

		opt.FN_REGEXP_CONTAINS: {
			{opt.STRING, opt.STRING, "return regexp.MustCompile(y).MatchString(x)"}},

		opt.FN_LPAD: {
			{opt.STRING, opt.INT64, "return leftPad(x, y, \" \")"}},

		opt.FN_RPAD: {
			{opt.STRING, opt.INT64, "return rightPad(x, y, \" \")"}},

		opt.FN_REPEAT: {
			{opt.STRING, opt.INT64, "return strings.Repeat(x, int(y))"}},

		opt.FN_ROUND: {
			{opt.DOUBLE, opt.INT64, "return math.Round(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{opt.NUMERIC, opt.INT64, "z, err := numericRound(x, y, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{opt.DOUBLE, opt.INT64, "return math.Trunc(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{opt.NUMERIC, opt.INT64, "z, err := numericRound(x, y, false); if err != nil { panic(err) }; return z"}},
	},
	Function2Null: map[opt.Function][]function2{
		opt.FN_IFNULL: {
			{opt.INT64, opt.INT64, "if x != nil { return x } else { return y }"},
			{opt.BOOL, opt.BOOL, "if x != nil { return x } else { return y }"},
			{opt.DOUBLE, opt.DOUBLE, "if x != nil { return x } else { return y }"},
			{opt.STRING, opt.STRING, "if x != nil { return x } else { return y }"},
			{opt.BYTES, opt.BYTES, "if x != nil { return x } else { return y }"},
			{opt.DATE, opt.DATE, "if x != nil { return x } else { return y }"},
			{opt.TIMESTAMP, opt.TIMESTAMP, "if x != nil { return x } else { return y }"},
			{opt.ENUM, opt.ENUM, "if x != nil { return x } else { return y }"},
			{opt.ARRAY, opt.ARRAY, "if x != nil { return x } else { return y }"},
			{opt.STRUCT, opt.STRUCT, "if x != nil { return x } else { return y }"},
			{opt.PROTO, opt.PROTO, "if x != nil { return x } else { return y }"},
			{opt.NUMERIC, opt.NUMERIC, "if x != nil { return x } else { return y }"}},
	},
	Function3: map[opt.Function][]function3{
		opt.FN_BETWEEN: {
			{opt.INT64, opt.INT64, opt.INT64, "return y <= x && x <= z"},
			{opt.BOOL, opt.BOOL, opt.BOOL, "return y == x || x == z"},
			{opt.DOUBLE, opt.DOUBLE, opt.DOUBLE, "return y <= x && x <= z"},
			{opt.STRING, opt.STRING, opt.STRING, "return y <= x && x <= z"},
			{opt.BYTES, opt.BYTES, opt.BYTES, "return bytes.Compare(y, x) <= 0 && bytes.Compare(x, z) <= 0"},
			{opt.DATE, opt.DATE, opt.DATE, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{opt.TIMESTAMP, opt.TIMESTAMP, opt.TIMESTAMP, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{opt.ENUM, opt.ENUM, opt.ENUM, "return y <= x && x <= z"},
			{opt.NUMERIC, opt.NUMERIC, opt.NUMERIC, "return y.Cmp(x) <= 0 && x.Cmp(z) <= 0"}},

		opt.FN_DATE_ADD: {
			{opt.DATE, opt.INT64, opt.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_TIMESTAMP_ADD: {
			{opt.TIMESTAMP, opt.INT64, opt.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_DATE_SUB: {
			{opt.DATE, opt.INT64, opt.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_TIMESTAMP_SUB: {
			{opt.TIMESTAMP, opt.INT64, opt.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_DATE_DIFF: {
			{opt.DATE, opt.DATE, opt.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_TIMESTAMP_DIFF: {
			{opt.TIMESTAMP, opt.TIMESTAMP, opt.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_DATE: {
			{opt.INT64, opt.INT64, opt.INT64, "return time.Date(int(x), time.Month(y), int(z), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_SUBSTR: {
			{opt.STRING, opt.INT64, opt.INT64, "return substr3(x, y, z)"}},

		opt.FN_REPLACE: {
			{opt.STRING, opt.STRING, opt.STRING, "return strings.Replace(x, y, z, -1)"}},

		opt.FN_REGEXP_REPLACE: {
			{opt.STRING, opt.STRING, opt.STRING, "return regexpReplace(x, y, z)"}},

		opt.FN_LPAD: {
			{opt.STRING, opt.INT64, opt.STRING, "return leftPad(x, y, z)"}},

		opt.FN_RPAD: {
			{opt.STRING, opt.INT64, opt.STRING, "return rightPad(x, y, z)"}},

		opt.FN_IF: {
			{opt.BOOL, opt.INT64, opt.INT64, "if x { return y } else { return z }"},
			{opt.BOOL, opt.BOOL, opt.BOOL, "if x { return y } else { return z }"},
			{opt.BOOL, opt.DOUBLE, opt.DOUBLE, "if x { return y } else { return z }"},
			{opt.BOOL, opt.STRING, opt.STRING, "if x { return y } else { return z }"},
			{opt.BOOL, opt.BYTES, opt.BYTES, "if x { return y } else { return z }"},
			{opt.BOOL, opt.DATE, opt.DATE, "if x { return y } else { return z }"},
			{opt.BOOL, opt.TIMESTAMP, opt.TIMESTAMP, "if x { return y } else { return z }"},
			{opt.BOOL, opt.ENUM, opt.ENUM, "if x { return y } else { return z }"},
			{opt.BOOL, opt.ARRAY, opt.ARRAY, "if x { return y } else { return z }"},
			{opt.BOOL, opt.STRUCT, opt.STRUCT, "if x { return y } else { return z }"},
			{opt.BOOL, opt.PROTO, opt.PROTO, "if x { return y } else { return z }"},
			{opt.BOOL, opt.NUMERIC, opt.NUMERIC, "if x { return y } else { return z }"}},
	},
	FunctionN: map[opt.Function][]functionN{
		opt.FN_IN: {
			{opt.INT64, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{opt.BOOL, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{opt.DOUBLE, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{opt.STRING, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{opt.BYTES, "for i := 1; i < len(args); i++ { if bytes.Equal(args[0], args[i]) { return true } }; return false"},
			{opt.DATE, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{opt.TIMESTAMP, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{opt.ENUM, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{opt.NUMERIC, "for i := 1; i < len(args); i++ { if args[0].Cmp(args[i]) == 0 { return true } }; return false"}},

		opt.FN_AND: {
			{opt.BOOL, "for _, x := range args { if !x { return false } }; return true"}},

		opt.FN_OR: {
			{opt.BOOL, "for _, x := range args { if x { return true } }; return false"}},

		opt.FN_CONCAT: {
			{opt.STRING, "var s strings.Builder; for _, x := range args { s.WriteString(x) }; return s.String()"}},

		opt.FN_GREATEST: {
			{opt.INT64, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{opt.BOOL, "greatest := args[0]; for _, x := range args[1:] { if !greatest { greatest = x } }; return greatest"},
			{opt.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{opt.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{opt.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{opt.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{opt.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{opt.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{opt.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) > 0 { greatest = x } }; return greatest"}},

		opt.FN_LEAST: {
			{opt.INT64, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{opt.BOOL, "greatest := args[0]; for _, x := range args[1:] { if greatest { greatest = x } }; return greatest"},
			{opt.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{opt.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{opt.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{opt.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{opt.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{opt.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{opt.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) < 0 { greatest = x } }; return greatest"}},
	},
	EqTypes: map[opt.Type]string{
		opt.INT64:     "x == y",
		opt.BOOL:      "x == y",
		opt.DOUBLE:    "x == y",
		opt.STRING:    "x == y",
		opt.BYTES:     "bytes.Compare(x, y) == 0",
		opt.DATE:      "x == y",
		opt.TIMESTAMP: "x == y",
		opt.ENUM:      "x == y",
		opt.NUMERIC:   "x == y",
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
				case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 1-argument null functions
			{{range $function, $signatures := $.Function1Null -}} 
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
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
				case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 2-argument null functions
			{{range $function, $signatures := $.Function2Null -}}
			case opt.{{$function}}:
				switch node.Types[0] {
				{{range $index, $signature := $signatures -}}
				case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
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
				case opt.{{$signature.Y}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}_{{$signature.Z}}(frame)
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
			case opt.{{$signature.Type}}: return node.{{$function}}_{{$signature.Type}}N(frame)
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
			case opt.{{$type}}:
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
