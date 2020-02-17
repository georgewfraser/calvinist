package main

import (
	"os"
	"text/template"

	"github.com/georgewfraser/calvinist/opt"
	"github.com/georgewfraser/calvinist/tuple"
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
	X      tuple.Kind
	Return string
}

type function2 struct {
	X, Y   tuple.Kind
	Return string
}

type function3 struct {
	X, Y, Z tuple.Kind
	Return  string
}

type functionN struct {
	Kind   tuple.Kind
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
	EqTypes       map[tuple.Kind]string
}{
	Function0: map[opt.Function]function0{
		opt.FN_CURRENT_DATE:      {"return time.Date(frame.Now().Year(), frame.Now().Month(), frame.Now().Day(), 0, 0, 0, 0, time.UTC)"},
		opt.FN_CURRENT_TIMESTAMP: {"return frame.Now()"},
		opt.FN_RAND:              {"return frame.Rand().Float64()"},
	},
	Function1Null: map[opt.Function][]function1{
		opt.FN_IS_NULL: {
			{tuple.INT64, "return x == nil"},
			{tuple.BOOL, "return x == nil"},
			{tuple.DOUBLE, "return x == nil"},
			{tuple.STRING, "return x == nil"},
			{tuple.BYTES, "return x == nil"},
			{tuple.DATE, "return x == nil"},
			{tuple.TIMESTAMP, "return x == nil"},
			{tuple.ENUM, "return x == nil"},
			{tuple.ARRAY, "return x == nil"},
			{tuple.STRUCT, "return x == nil"},
			{tuple.NUMERIC, "return x == nil"}},
	},
	Function1: map[opt.Function][]function1{
		opt.FN_UNARY_MINUS: {
			{tuple.INT64, "return -x"},
			{tuple.DOUBLE, "return -x"},
			{tuple.NUMERIC, "return new(big.Int).Neg(x)"}},

		opt.FN_BITWISE_NOT: {
			{tuple.INT64, "return ^x"}},

		opt.FN_BIT_COUNT: {
			{tuple.INT64, "return int64(bits.OnesCount64(uint64(x)))"}},

		opt.FN_NOT: {
			{tuple.BOOL, "return !x"}},

		opt.FN_EXTRACT_DATE: {
			{tuple.TIMESTAMP, "return extractDate(x)"}},

		opt.FN_DATE_FROM_UNIX_DATE: {
			{tuple.INT64, "return time.Date(1970, 1, int(x + 1), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_SECONDS: {
			{tuple.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MILLIS: {
			{tuple.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_FROM_UNIX_MICROS: {
			{tuple.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP_SECONDS: {
			{tuple.INT64, "return time.Unix(x, 0)"}},

		opt.FN_TIMESTAMP_MILLIS: {
			{tuple.INT64, "return time.Unix(x / 1000, x % 1000 * 1000000)"}},

		opt.FN_TIMESTAMP_MICROS: {
			{tuple.INT64, "return time.Unix(x / 1000000, x % 1000000 * 1000)"}},

		opt.FN_TIMESTAMP: {
			{tuple.STRING, "t, err := parseTimestamp([]rune(x), time.UTC); if err != nil { panic(err) }; return t"}},

		opt.FN_UNIX_DATE: {
			{tuple.DATE, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 86400000"}},

		opt.FN_UNIX_SECONDS_FROM_TIMESTAMP: {
			{tuple.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 1000"}},

		opt.FN_UNIX_MILLIS_FROM_TIMESTAMP: {
			{tuple.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds()"}},

		opt.FN_UNIX_MICROS_FROM_TIMESTAMP: {
			{tuple.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Microseconds()"}},

		opt.FN_LOWER: {
			{tuple.STRING, "return strings.ToLower(x)"}},

		opt.FN_UPPER: {
			{tuple.STRING, "return strings.ToUpper(x)"}},

		opt.FN_LENGTH: {
			{tuple.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TRIM: {
			{tuple.STRING, "return strings.TrimSpace(x)"}},

		opt.FN_LTRIM: {
			{tuple.STRING, "return strings.TrimLeftFunc(x, unicode.IsSpace)"}},

		opt.FN_RTRIM: {
			{tuple.STRING, "return strings.TrimRightFunc(x, unicode.IsSpace)"}},

		opt.FN_BYTE_LENGTH: {
			{tuple.STRING, "return int64(len(x))"}},

		opt.FN_CHAR_LENGTH: {
			{tuple.STRING, "return int64(len([]rune(x)))"}},

		opt.FN_TO_BASE64: {
			{tuple.BYTES, "return base64.StdEncoding.EncodeToString(x)"}},

		opt.FN_TO_HEX: {
			{tuple.BYTES, "return hex.EncodeToString(x)"}},

		opt.FN_FROM_BASE64: {
			{tuple.STRING, "bs, _ := base64.StdEncoding.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_FROM_HEX: {
			{tuple.STRING, "bs, _ := hex.DecodeString(x); return bs"}}, // TODO errors

		opt.FN_REVERSE: {
			{tuple.STRING, "return reverse(x)"}},

		opt.FN_ABS: {
			{tuple.INT64, "if x < 0 { return -x }; return x"},
			{tuple.DOUBLE, "if x < 0 { return -x }; return x"},
			{tuple.NUMERIC, "if x.Sign() < 0 { return new(big.Int).Neg(x) }; return x"}},

		opt.FN_SIGN: {
			{tuple.INT64, "if x < 0 { return int64(-1) }; if x > 0 { return int64(1) }; return int64(0)"},
			{tuple.DOUBLE, "if math.IsNaN(x) { return math.NaN() }; if x < 0 { return -1.0 }; if x > 0 { return 1.0 }; return 0.0"},
			{tuple.NUMERIC, "switch x.Sign() { case -1: return big.NewInt(-1e9); case 1: return big.NewInt(1e9); default: return big.NewInt(0) }"}},

		opt.FN_IS_INF: {
			{tuple.DOUBLE, "return math.IsInf(x, 0)"}},

		opt.FN_IS_NAN: {
			{tuple.DOUBLE, "return math.IsNaN(x)"}},

		opt.FN_SQRT: {
			{tuple.DOUBLE, "return math.Sqrt(x)"}},

		opt.FN_EXP: {
			{tuple.DOUBLE, "return math.Exp(x)"}},

		opt.FN_LN: {
			{tuple.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG: {
			{tuple.DOUBLE, "return math.Log(x)"}},

		opt.FN_LOG10: {
			{tuple.DOUBLE, "return math.Log10(x)"}},

		opt.FN_ROUND: {
			{tuple.DOUBLE, "return math.Round(x)"},
			{tuple.NUMERIC, "z, err := numericRound(x, 0, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{tuple.DOUBLE, "return math.Trunc(x)"},
			{tuple.NUMERIC, "z, err := numericRound(x, 0, false); if err != nil { panic(err) }; return z"}},

		opt.FN_CEIL: {
			{tuple.DOUBLE, "return math.Ceil(x)"},
			{tuple.NUMERIC, "z, err := numericCeil(x); if err != nil { panic(err) }; return z"}},

		opt.FN_FLOOR: {
			{tuple.DOUBLE, "return math.Floor(x)"},
			{tuple.NUMERIC, "z, err := numericFloor(x); if err != nil { panic(err) }; return z"}},

		opt.FN_COS: {
			{tuple.DOUBLE, "return math.Cos(x)"}},

		opt.FN_COSH: {
			{tuple.DOUBLE, "return math.Cosh(x)"}},

		opt.FN_ACOS: {
			{tuple.DOUBLE, "return math.Acos(x)"}},

		opt.FN_ACOSH: {
			{tuple.DOUBLE, "return math.Acosh(x)"}},

		opt.FN_SIN: {
			{tuple.DOUBLE, "return math.Sin(x)"}},

		opt.FN_SINH: {
			{tuple.DOUBLE, "return math.Sinh(x)"}},

		opt.FN_ASIN: {
			{tuple.DOUBLE, "return math.Asin(x)"}},

		opt.FN_ASINH: {
			{tuple.DOUBLE, "return math.Asinh(x)"}},

		opt.FN_TAN: {
			{tuple.DOUBLE, "return math.Tan(x)"}},

		opt.FN_TANH: {
			{tuple.DOUBLE, "return math.Tanh(x)"}},

		opt.FN_ATAN: {
			{tuple.DOUBLE, "return math.Atan(x)"}},

		opt.FN_ATANH: {
			{tuple.DOUBLE, "return math.Atanh(x)"}},
	},
	Function2: map[opt.Function][]function2{
		opt.FN_ADD: {
			{tuple.INT64, tuple.INT64, "return x + y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x + y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return new(big.Int).Add(x, y)"}},

		opt.FN_SUBTRACT: {
			{tuple.INT64, tuple.INT64, "return x - y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x - y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return new(big.Int).Sub(x, y)"}},

		opt.FN_DIVIDE: {
			{tuple.DOUBLE, tuple.DOUBLE, "return x / y"},
			{tuple.NUMERIC, tuple.NUMERIC, "z, err := numericDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MULTIPLY: {
			{tuple.INT64, tuple.INT64, "return x * y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x * y"},
			{tuple.NUMERIC, tuple.NUMERIC, "z, err := numericMul(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_BITWISE_OR: {
			{tuple.INT64, tuple.INT64, "return x | y"}},

		opt.FN_BITWISE_XOR: {
			{tuple.INT64, tuple.INT64, "return x ^ y"}},

		opt.FN_BITWISE_AND: {
			{tuple.INT64, tuple.INT64, "return x & y"}},

		opt.FN_EQUAL: {
			{tuple.INT64, tuple.INT64, "return x == y"},
			{tuple.BOOL, tuple.BOOL, "return x == y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x == y"},
			{tuple.STRING, tuple.STRING, "return x == y"},
			{tuple.BYTES, tuple.BYTES, "return bytes.Equal(x, y)"},
			{tuple.DATE, tuple.DATE, "return x.Equal(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return x.Equal(y)"},
			{tuple.ENUM, tuple.ENUM, "return x == y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) == 0"}},

		opt.FN_NOT_EQUAL: {
			{tuple.INT64, tuple.INT64, "return x != y"},
			{tuple.BOOL, tuple.BOOL, "return x != y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x != y"},
			{tuple.STRING, tuple.STRING, "return x != y"},
			{tuple.BYTES, tuple.BYTES, "return !bytes.Equal(x, y)"},
			{tuple.DATE, tuple.DATE, "return !x.Equal(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return !x.Equal(y)"},
			{tuple.ENUM, tuple.ENUM, "return x != y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) != 0"}},

		opt.FN_LESS: {
			{tuple.INT64, tuple.INT64, "return x < y"},
			{tuple.BOOL, tuple.BOOL, "return !x && y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x < y"},
			{tuple.STRING, tuple.STRING, "return x < y"},
			{tuple.BYTES, tuple.BYTES, "return bytes.Compare(x, y) < 0"},
			{tuple.DATE, tuple.DATE, "return x.Before(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return x.Before(y)"},
			{tuple.ENUM, tuple.ENUM, "return x < y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) < 0"}},

		opt.FN_LESS_OR_EQUAL: {
			{tuple.INT64, tuple.INT64, "return x <= y"},
			{tuple.BOOL, tuple.BOOL, "return !x || y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x <= y"},
			{tuple.STRING, tuple.STRING, "return x <= y"},
			{tuple.BYTES, tuple.BYTES, "return bytes.Compare(x, y) <= 0"},
			{tuple.DATE, tuple.DATE, "return x.Before(y) || x.Equal(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return x.Before(y) || x.Equal(y)"},
			{tuple.ENUM, tuple.ENUM, "return x <= y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) <= 0"}},

		opt.FN_GREATER_OR_EQUAL: {
			{tuple.INT64, tuple.INT64, "return x >= y"},
			{tuple.BOOL, tuple.BOOL, "return x || !y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x >= y"},
			{tuple.STRING, tuple.STRING, "return x >= y"},
			{tuple.BYTES, tuple.BYTES, "return bytes.Compare(x, y) >= 0"},
			{tuple.DATE, tuple.DATE, "return x.After(y) || x.Equal(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return x.After(y) || x.Equal(y)"},
			{tuple.ENUM, tuple.ENUM, "return x >= y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) >= 0"}},

		opt.FN_GREATER: {
			{tuple.INT64, tuple.INT64, "return x > y"},
			{tuple.BOOL, tuple.BOOL, "return x && !y"},
			{tuple.DOUBLE, tuple.DOUBLE, "return x > y"},
			{tuple.STRING, tuple.STRING, "return x > y"},
			{tuple.BYTES, tuple.BYTES, "return bytes.Compare(x, y) > 0"},
			{tuple.DATE, tuple.DATE, "return x.After(y)"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "return x.After(y)"},
			{tuple.ENUM, tuple.ENUM, "return x > y"},
			{tuple.NUMERIC, tuple.NUMERIC, "return x.Cmp(y) > 0"}},

		opt.FN_POW: {
			{tuple.DOUBLE, tuple.DOUBLE, "return math.Pow(x, y)"},
			{tuple.NUMERIC, tuple.NUMERIC, "z, err := numericPow(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_LOG: {
			{tuple.DOUBLE, tuple.DOUBLE, "return logb(x, y)"}},

		opt.FN_DIV: {
			{tuple.INT64, tuple.INT64, "return x / y"},
			{tuple.NUMERIC, tuple.NUMERIC, "z, err := numericIntDiv(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_MOD: {
			{tuple.INT64, tuple.INT64, "return x % y"},
			{tuple.NUMERIC, tuple.NUMERIC, "z, err := numericMod(x, y); if err != nil { panic(err) }; return z"}},

		opt.FN_ATAN2: {
			{tuple.DOUBLE, tuple.DOUBLE, "return math.Atan2(x, y)"}},

		opt.FN_BITWISE_LEFT_SHIFT: {
			{tuple.INT64, tuple.INT64, "return x << y"}},

		opt.FN_BITWISE_RIGHT_SHIFT: {
			{tuple.INT64, tuple.INT64, "return x >> y"}},

		opt.FN_LIKE: {
			{tuple.STRING, tuple.STRING, "return like(x, y)"}},

		opt.FN_EXTRACT: {
			{tuple.DATE, tuple.ENUM, "return extractTimestampPart(x, y)"},
			{tuple.TIMESTAMP, tuple.ENUM, "return extractTimestampPart(x, y)"}},

		opt.FN_DATE_TRUNC: {
			{tuple.DATE, tuple.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP_TRUNC: {
			{tuple.TIMESTAMP, tuple.ENUM, "return timestampTrunc(x, y)"}},

		opt.FN_TIMESTAMP: {
			{tuple.STRING, tuple.STRING, "zone, err := time.LoadLocation(y); if err != nil { panic(err) }; t, err := parseTimestamp([]rune(x), zone); if err != nil { panic(err) }; return t"}},

		opt.FN_STRPOS: {
			{tuple.STRING, tuple.STRING, "return int64(strings.Index(x, y)) + 1"}},

		opt.FN_STARTS_WITH: {
			{tuple.STRING, tuple.STRING, "return strings.HasPrefix(x, y)"}},

		opt.FN_ENDS_WITH: {
			{tuple.STRING, tuple.STRING, "return strings.HasSuffix(x, y)"}},

		opt.FN_SUBSTR: {
			{tuple.STRING, tuple.INT64, "return substr2(x, y)"}},

		opt.FN_TRIM: {
			{tuple.STRING, tuple.STRING, "return strings.Trim(x, y)"}},

		opt.FN_LTRIM: {
			{tuple.STRING, tuple.STRING, "return strings.TrimLeft(x, y)"}},

		opt.FN_RTRIM: {
			{tuple.STRING, tuple.STRING, "return strings.TrimRight(x, y)"}},

		opt.FN_REGEXP_EXTRACT: {
			{tuple.STRING, tuple.STRING, "match, isNull := regexpExtract(x, y); if isNull { return nil }; return match"}},

		opt.FN_REGEXP_EXTRACT_ALL: {
			{tuple.STRING, tuple.STRING, "return regexpExtractAll(x, y)"}},

		opt.FN_SPLIT: {
			{tuple.STRING, tuple.STRING, "return strings.Split(x, y)"}},

		opt.FN_REGEXP_CONTAINS: {
			{tuple.STRING, tuple.STRING, "return regexp.MustCompile(y).MatchString(x)"}},

		opt.FN_LPAD: {
			{tuple.STRING, tuple.INT64, "return leftPad(x, y, \" \")"}},

		opt.FN_RPAD: {
			{tuple.STRING, tuple.INT64, "return rightPad(x, y, \" \")"}},

		opt.FN_REPEAT: {
			{tuple.STRING, tuple.INT64, "return strings.Repeat(x, int(y))"}},

		opt.FN_ROUND: {
			{tuple.DOUBLE, tuple.INT64, "return math.Round(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{tuple.NUMERIC, tuple.INT64, "z, err := numericRound(x, y, true); if err != nil { panic(err) }; return z"}},

		opt.FN_TRUNC: {
			{tuple.DOUBLE, tuple.INT64, "return math.Trunc(x * math.Pow10(int(y))) / math.Pow10(int(y))"},
			{tuple.NUMERIC, tuple.INT64, "z, err := numericRound(x, y, false); if err != nil { panic(err) }; return z"}},
	},
	Function2Null: map[opt.Function][]function2{
		opt.FN_IFNULL: {
			{tuple.INT64, tuple.INT64, "if x != nil { return x } else { return y }"},
			{tuple.BOOL, tuple.BOOL, "if x != nil { return x } else { return y }"},
			{tuple.DOUBLE, tuple.DOUBLE, "if x != nil { return x } else { return y }"},
			{tuple.STRING, tuple.STRING, "if x != nil { return x } else { return y }"},
			{tuple.BYTES, tuple.BYTES, "if x != nil { return x } else { return y }"},
			{tuple.DATE, tuple.DATE, "if x != nil { return x } else { return y }"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, "if x != nil { return x } else { return y }"},
			{tuple.ENUM, tuple.ENUM, "if x != nil { return x } else { return y }"},
			{tuple.ARRAY, tuple.ARRAY, "if x != nil { return x } else { return y }"},
			{tuple.STRUCT, tuple.STRUCT, "if x != nil { return x } else { return y }"},
			{tuple.NUMERIC, tuple.NUMERIC, "if x != nil { return x } else { return y }"}},
	},
	Function3: map[opt.Function][]function3{
		opt.FN_BETWEEN: {
			{tuple.INT64, tuple.INT64, tuple.INT64, "return y <= x && x <= z"},
			{tuple.BOOL, tuple.BOOL, tuple.BOOL, "return y == x || x == z"},
			{tuple.DOUBLE, tuple.DOUBLE, tuple.DOUBLE, "return y <= x && x <= z"},
			{tuple.STRING, tuple.STRING, tuple.STRING, "return y <= x && x <= z"},
			{tuple.BYTES, tuple.BYTES, tuple.BYTES, "return bytes.Compare(y, x) <= 0 && bytes.Compare(x, z) <= 0"},
			{tuple.DATE, tuple.DATE, tuple.DATE, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{tuple.TIMESTAMP, tuple.TIMESTAMP, tuple.TIMESTAMP, "return (y.Before(x) || y.Equal(x)) && (x.Before(z) || x.Equal(z))"},
			{tuple.ENUM, tuple.ENUM, tuple.ENUM, "return y <= x && x <= z"},
			{tuple.NUMERIC, tuple.NUMERIC, tuple.NUMERIC, "return y.Cmp(x) <= 0 && x.Cmp(z) <= 0"}},

		opt.FN_DATE_ADD: {
			{tuple.DATE, tuple.INT64, tuple.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_TIMESTAMP_ADD: {
			{tuple.TIMESTAMP, tuple.INT64, tuple.ENUM, "return timestampAdd(x, y, z)"}},

		opt.FN_DATE_SUB: {
			{tuple.DATE, tuple.INT64, tuple.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_TIMESTAMP_SUB: {
			{tuple.TIMESTAMP, tuple.INT64, tuple.ENUM, "return timestampAdd(x, -y, z)"}},

		opt.FN_DATE_DIFF: {
			{tuple.DATE, tuple.DATE, tuple.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_TIMESTAMP_DIFF: {
			{tuple.TIMESTAMP, tuple.TIMESTAMP, tuple.ENUM, "return timestampDiff(x, y, z)"}},

		opt.FN_DATE: {
			{tuple.INT64, tuple.INT64, tuple.INT64, "return time.Date(int(x), time.Month(y), int(z), 0, 0, 0, 0, time.UTC)"}},

		opt.FN_SUBSTR: {
			{tuple.STRING, tuple.INT64, tuple.INT64, "return substr3(x, y, z)"}},

		opt.FN_REPLACE: {
			{tuple.STRING, tuple.STRING, tuple.STRING, "return strings.Replace(x, y, z, -1)"}},

		opt.FN_REGEXP_REPLACE: {
			{tuple.STRING, tuple.STRING, tuple.STRING, "return regexpReplace(x, y, z)"}},

		opt.FN_LPAD: {
			{tuple.STRING, tuple.INT64, tuple.STRING, "return leftPad(x, y, z)"}},

		opt.FN_RPAD: {
			{tuple.STRING, tuple.INT64, tuple.STRING, "return rightPad(x, y, z)"}},

		opt.FN_IF: {
			{tuple.BOOL, tuple.INT64, tuple.INT64, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.BOOL, tuple.BOOL, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.DOUBLE, tuple.DOUBLE, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.STRING, tuple.STRING, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.BYTES, tuple.BYTES, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.DATE, tuple.DATE, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.TIMESTAMP, tuple.TIMESTAMP, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.ENUM, tuple.ENUM, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.ARRAY, tuple.ARRAY, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.STRUCT, tuple.STRUCT, "if x { return y } else { return z }"},
			{tuple.BOOL, tuple.NUMERIC, tuple.NUMERIC, "if x { return y } else { return z }"}},
	},
	FunctionN: map[opt.Function][]functionN{
		opt.FN_IN: {
			{tuple.INT64, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{tuple.BOOL, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{tuple.DOUBLE, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{tuple.STRING, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{tuple.BYTES, "for i := 1; i < len(args); i++ { if bytes.Equal(args[0], args[i]) { return true } }; return false"},
			{tuple.DATE, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{tuple.TIMESTAMP, "for i := 1; i < len(args); i++ { if args[0].Equal(args[i]) { return true } }; return false"},
			{tuple.ENUM, "for i := 1; i < len(args); i++ { if args[0] == args[i] { return true } }; return false"},
			{tuple.NUMERIC, "for i := 1; i < len(args); i++ { if args[0].Cmp(args[i]) == 0 { return true } }; return false"}},

		opt.FN_AND: {
			{tuple.BOOL, "for _, x := range args { if !x { return false } }; return true"}},

		opt.FN_OR: {
			{tuple.BOOL, "for _, x := range args { if x { return true } }; return false"}},

		opt.FN_CONCAT: {
			{tuple.STRING, "var s strings.Builder; for _, x := range args { s.WriteString(x) }; return s.String()"}},

		opt.FN_GREATEST: {
			{tuple.INT64, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{tuple.BOOL, "greatest := args[0]; for _, x := range args[1:] { if !greatest { greatest = x } }; return greatest"},
			{tuple.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{tuple.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{tuple.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) > 0 { greatest = x } }; return greatest"},
			{tuple.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{tuple.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.After(greatest) { greatest = x } }; return greatest"},
			{tuple.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x > greatest { greatest = x } }; return greatest"},
			{tuple.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) > 0 { greatest = x } }; return greatest"}},

		opt.FN_LEAST: {
			{tuple.INT64, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{tuple.BOOL, "greatest := args[0]; for _, x := range args[1:] { if greatest { greatest = x } }; return greatest"},
			{tuple.DOUBLE, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{tuple.STRING, "greatest := args[0]; for _, x := range args[1:] { if strings.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{tuple.BYTES, "greatest := args[0]; for _, x := range args[1:] { if bytes.Compare(x, greatest) < 0 { greatest = x } }; return greatest"},
			{tuple.DATE, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{tuple.TIMESTAMP, "greatest := args[0]; for _, x := range args[1:] { if x.Before(greatest) { greatest = x } }; return greatest"},
			{tuple.ENUM, "greatest := args[0]; for _, x := range args[1:] { if x < greatest { greatest = x } }; return greatest"},
			{tuple.NUMERIC, "greatest := args[0]; for _, x := range args[1:] { if x.Cmp(greatest) < 0 { greatest = x } }; return greatest"}},
	},
	EqTypes: map[tuple.Kind]string{
		tuple.INT64:     "x == y",
		tuple.BOOL:      "x == y",
		tuple.DOUBLE:    "x == y",
		tuple.STRING:    "x == y",
		tuple.BYTES:     "bytes.Compare(x, y) == 0",
		tuple.DATE:      "x == y",
		tuple.TIMESTAMP: "x == y",
		tuple.ENUM:      "x == y",
		tuple.NUMERIC:   "x == y",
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

	"github.com/georgewfraser/calvinist/tuple"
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
func (node Call) {{$function}}_{{$signature.Kind}}N(frame Frame) interface{} {
	args := make([]{{$signature.Kind.Name}}, len(node.Args))
	returnNil := false
	for i, node := range node.Args {
		eval := node.Execute(frame)
		if eval == nil {
			returnNil = true
		} else {
			args[i] = eval.({{$signature.Kind.Name}})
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
				switch node.Types[0].Kind {
				{{range $index, $signature := $signatures -}}
				case tuple.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 1-argument null functions
			{{range $function, $signatures := $.Function1Null -}} 
			case opt.{{$function}}:
				switch node.Types[0].Kind {
				{{range $index, $signature := $signatures -}}
				case tuple.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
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
				switch node.Types[0].Kind {
				{{range $index, $signature := $signatures -}}
				case tuple.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
				{{end -}}
				default: panic(node.Types[0])
				}
			{{end -}}
			// 2-argument null functions
			{{range $function, $signatures := $.Function2Null -}}
			case opt.{{$function}}:
				switch node.Types[0].Kind {
				{{range $index, $signature := $signatures -}}
				case tuple.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}(frame)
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
				switch node.Types[1].Kind {
				{{range $index, $signature := $signatures -}}
				case tuple.{{$signature.Y}}: return node.{{$function}}_{{$signature.X}}_{{$signature.Y}}_{{$signature.Z}}(frame)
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
			switch node.Types[0].Kind {
			{{range $index, $signature := $signatures -}}
			case tuple.{{$signature.Kind}}: return node.{{$function}}_{{$signature.Kind}}N(frame)
			{{end -}}
			default: panic(node.Types[0])
			}
		{{end -}}
		// Special cases
		case opt.FN_CASE_NO_VALUE: 
			return node.CASE_NO_VALUE(frame)
		case opt.FN_CASE_WITH_VALUE: 
			switch node.Types[0].Kind {
			{{range $type, $eq := $.EqTypes -}}
			case tuple.{{$type}}:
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
