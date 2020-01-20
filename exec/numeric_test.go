package exec

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func numeric(value string) *big.Int {
	if strings.ContainsRune(value, 'e') {
		return numericE(value)
	}
	if strings.ContainsRune(value, '.') {
		return numericDec(value)
	}
	return numericInt(value)
}

func numericE(value string) *big.Int {
	split := strings.Split(value, "e")
	if len(split) != 2 {
		panic(value)
	}
	left, right := split[0], split[1]
	var intPart big.Int
	_, ok := intPart.SetString(left, 10)
	if !ok {
		panic(value)
	}
	expPart, err := strconv.Atoi(right)
	if err != nil {
		panic(value)
	}
	if expPart < -9 || 29 < expPart {
		panic(value)
	}
	var scalePart big.Int
	scalePart.Exp(big.NewInt(10), big.NewInt(int64(expPart)+9), nil)
	var result big.Int
	result.Mul(&intPart, &scalePart)
	return &result
}

func numericDec(value string) *big.Int {
	split := strings.Split(value, ".")
	if len(split) != 2 {
		panic(value)
	}
	left, right := split[0], split[1]
	if len(right) > 9 {
		panic(value)
	}
	value = left + right + strings.Repeat("0", 9-len(right))
	var parse big.Int
	_, ok := parse.SetString(value, 10)
	if !ok {
		panic(value)
	}
	return &parse
}

func numericInt(value string) *big.Int {
	var parse big.Int
	_, ok := parse.SetString(value, 10)
	if !ok {
		panic(value)
	}
	parse.Mul(&parse, big.NewInt(1e9))
	return &parse
}

func numericValue(value int64) *big.Int {
	n := big.NewInt(value)
	n.Mul(n, big.NewInt(1e9))
	return n
}

func numericAsString(value *big.Int) string {
	s := value.String()
	if len(s) < 10 {
		s = strings.Repeat("0", 10-len(s)) + s
	}
	left, right := s[:len(s)-9], s[len(s)-9:]
	return left + "." + right
}

func mustNumericDiv(x, y *big.Int) *big.Int {
	z, err := numericDiv(x, y)
	if err != nil {
		panic(err)
	}
	return z
}

var numericMulTests = []struct {
	expect *big.Int
	err    error
	x, y   *big.Int
}{
	{numericZero(), nil, numericZero(), numericValue(2)},
	{numericMaxValue(), nil, numericMaxValue(), numericValue(1)},
	{numericMinValue(), nil, numericMinValue(), numericValue(1)},

	// 6 * 0.5
	{numericValue(3), nil, numericValue(6), numeric("0.5")},
	{numericValue(-3), nil, numericValue(6), numeric("-0.5")},
	{numericValue(3), nil, numericValue(-6), numeric("-0.5")},

	// Max uint32_t * max uint32_t.
	{numeric("18446744073709551616"), nil, numeric("4294967296"), numeric("4294967296")},
	{numeric("-18446744073709551616"), nil, numeric("-4294967296"), numeric("4294967296")},
	{numeric("-18446744073709551616"), nil, numeric("4294967296"), numeric("-4294967296")},
	{numeric("18446744073709551616"), nil, numeric("-4294967296"), numeric("-4294967296")},

	// Rounding.
	// 2.4999999975 -> 2.499999998
	{numeric("2.499999998"), nil, numeric("0.999999999"), numeric("2.5")},
	{numeric("-2.499999998"), nil, numeric("-0.999999999"), numeric("2.5")},
	{numeric("-2.499999998"), nil, numeric("0.999999999"), numeric("-2.5")},
	{numeric("2.499999998"), nil, numeric("-0.999999999"), numeric("-2.5")},
	// 2.6999999973 -> 2.699999997
	{numeric("2.699999997"), nil, numeric("0.999999999"), numeric("2.7")},

	{numericMaxValue(), nil, numeric("33333333333333333333333333333.333333333"), numericValue(3)},
	{numericMinValue(), nil, numeric("-33333333333333333333333333333.333333333"), numericValue(3)},

	// Roundtrip division/multiplication.
	{numeric("18446744073709551616"), nil, mustNumericDiv(numeric("18446744073709551616"), numericValue(4294967296)), numericValue(4294967296)},
	{numericMaxValue(), nil, mustNumericDiv(numericMaxValue(), numeric("33333333333333333333333333333.333333333")), numeric("33333333333333333333333333333.333333333")},

	{nil, numericOverflow{}, numericMaxValue(), numericValue(2)},
	{nil, numericOverflow{}, numericMinValue(), numericValue(2)},
	{nil, numericOverflow{}, numericMaxValue(), numeric("1.000000001")},
	{nil, numericOverflow{}, numericMinValue(), numeric("1.000000001")},
	{nil, numericOverflow{}, numericValue(500000000000000), numericValue(200000000000000)},
	{nil, numericOverflow{}, numericValue(-500000000000000), numericValue(200000000000000)},
	{nil, numericOverflow{}, numericValue(500000000000000), numericValue(-200000000000000)},
	{nil, numericOverflow{}, numericValue(-500000000000000), numericValue(-200000000000000)},
}

func TestNumericMultiply(t *testing.T) {
	for _, tt := range numericMulTests {
		actual, err := numericMul(tt.x, tt.y)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", actual, ")", tt.err, numericAsString(tt.x), "*", numericAsString(tt.y))
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, numericAsString(tt.x), numericAsString(tt.y))
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "(", numericAsString(tt.x), "*", numericAsString(tt.y), ")")
			}
		}
	}
}

var numericDivTests = []struct {
	expect *big.Int
	err    error
	x, y   *big.Int
}{
	{numericValue(3), nil, numericValue(6), numericValue(2)},
	{numericValue(-3), nil, numericValue(-6), numericValue(2)},
	{numericValue(-3), nil, numericValue(6), numericValue(-2)},
	{numericValue(3), nil, numericValue(-6), numericValue(-2)},
	{numeric("33333333333333333333333333333.333333333"), nil, numericMaxValue(), numericValue(3)},
	{numeric("-33333333333333333333333333333.333333333"), nil, numericMinValue(), numericValue(3)},
	{numeric("0.333333333"), nil, numericValue(1), numericValue(3)},
	{numericValue(1), nil, numericMaxValue(), numericMaxValue()},
	{numericValue(1), nil, numericMinValue(), numericMinValue()},
	{numericValue(-1), nil, numericMaxValue(), numericMinValue()},
	{numeric("3"), nil, numericMaxValue(), numeric("33333333333333333333333333333.333333333")},
	{numeric("-3"), nil, numericMinValue(), numeric("33333333333333333333333333333.333333333")},
	{numeric("2.5"), nil, numericValue(5), numericValue(2)},
	{numericValue(4294967296), nil, numeric("18446744073709551616"), numericValue(4294967296)},
	{numericValue(10), nil, numericValue(5), numeric("0.5")},
	{numeric("0.000000003"), nil, numeric("100000000000000000000"), numeric("33333333333333333333333333333")},

	// Rounding.
	{numeric("0.666666667"), nil, numericValue(2), numericValue(3)},
	{numeric("-0.666666667"), nil, numericValue(-2), numericValue(3)},
	{numeric("-0.666666667"), nil, numericValue(2), numericValue(-3)},

	// Specific test cases that exercise rarely executed branches in the division
	// algorithm.
	{numeric("2367730588486448005.037486330"), nil, numeric("72532070012368178591038012.422501607"), numeric("30633582.37")},
	{numeric("-1356135723410310462967487.051135118"), nil, numeric("75968009597863048104202226663"), numeric("-56017.999")},

	{nil, divisionByZero{}, numericValue(1), numericValue(0)},
	{nil, numericOverflow{}, numericMaxValue(), numeric("0.3")},
	{nil, numericOverflow{}, numericMinValue(), numeric("0.3")},
	{nil, numericOverflow{}, numericMaxValue(), numeric("0.999999999")},
	{nil, numericOverflow{}, numericMaxValue(), numeric("0.000000001")},
}

func TestNumericDiv(t *testing.T) {
	for _, tt := range numericDivTests {
		actual, err := numericDiv(tt.x, tt.y)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, numericAsString(tt.x), "/", numericAsString(tt.y))
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, numericAsString(tt.x), numericAsString(tt.y))
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "(", numericAsString(tt.x), "/", numericAsString(tt.y), ")")
			}
		}
	}
}

var numericPowTests = []struct {
	expect *big.Int
	err    error
	x, y   *big.Int
}{
	{numeric("100"), nil, numericValue(10), numericValue(2)},
	{numeric("0.01"), nil, numericValue(10), numericValue(-2)},
	{numericValue(1), nil, numericMaxValue(), numericValue(0)},
	{numericValue(1), nil, numericMinValue(), numericValue(0)},
	{numericValue(0), nil, numericValue(0), numeric("10")},
	{numericValue(3), nil, numericValue(3), numericValue(1)},
	{numericValue(-3), nil, numericValue(-3), numericValue(1)},
	{numericValue(9), nil, numericValue(3), numericValue(2)},
	{numericValue(9), nil, numericValue(-3), numericValue(2)},
	{numericValue(32768), nil, numericValue(2), numericValue(15)},
	{numericValue(-32768), nil, numericValue(-2), numericValue(15)},
	{numericMaxValue(), nil, numericMaxValue(), numericValue(1)},
	{numericMinValue(), nil, numericMinValue(), numericValue(1)},
	{numeric("0.01"), nil, numeric("0.1"), numeric("2")},
	{numeric("0.001"), nil, numeric("0.1"), numeric("3")},
	{numeric("0.0001"), nil, numeric("0.1"), numeric("4")},

	{numeric("1.000100005"), nil, numeric("1.00001"), numeric("10")},
	{numeric("86.497558594"), nil, numeric("1.5"), numeric("11")},
	{numeric("-86.497558594"), nil, numeric("-1.5"), numeric("11")},
	{numeric("21916.681339078"), nil, numeric("1.001"), numeric("10000")},

	// Negative exponent.
	{numeric("0.2"), nil, numeric("5"), numeric("-1")},
	{numeric("-0.2"), nil, numeric("-5"), numeric("-1")},
	{numeric("1"), nil, numeric("1"), numeric("-10")},
	{numeric("1"), nil, numeric("-1"), numeric("-10")},
	{numeric("-1"), nil, numeric("-1"), numeric("-11")},
	{numeric("10000000000"), nil, numeric("0.1"), numeric("-10")},
	{numeric("10000000000"), nil, numeric("-0.1"), numeric("-10")},
	{numeric("-100000000000"), nil, numeric("-0.1"), numeric("-11")},
	{numeric("10000000000000000000000000000"), nil, numeric("0.1"), numeric("-28")},

	// Fractional exponent.
	{numeric("2"), nil, numericValue(4), numeric("0.5")},
	{numeric("0.5"), nil, numericValue(4), numeric("-0.5")},
	{numeric("8"), nil, numericValue(4), numeric("1.5")},
	{numeric("0.125"), nil, numericValue(4), numeric("-1.5")},
	{numeric("32"), nil, numericValue(4), numeric("2.5")},
	{numeric("0.03125"), nil, numericValue(4), numeric("-2.5")},
	{numeric("30000000000"), nil, numeric("900000000000000000000"), numeric("0.5")},
	{numeric("316227766016837.9375"), nil, numericMaxValue(), numeric("0.5")},
	{numeric("12345678912345"), nil, numeric("152415787806720022193399025"), numeric("0.5")},

	// Underflow.
	{numericValue(0), nil, numeric("0.1"), numeric("10")},
	{numericValue(0), nil, numeric("10000000"), numeric("-2")},
	{numericValue(0), nil, numeric("5.123"), numeric("-40")},
	{numericValue(0), nil, numeric("-5.123"), numeric("-40")},

	// Divide by 0.
	{nil, divisionByZero{}, numericValue(0), numeric("-2")},

	// Overflow.
	{nil, numericOverflow{}, numericMaxValue(), numeric("2")},
	{nil, numericOverflow{}, numericMinValue(), numeric("2")},
	{nil, numericOverflow{}, numeric("5.123"), numeric("50")},
	{nil, numericOverflow{}, numeric("-5.123"), numeric("50")},
}

func TestNumericPow(t *testing.T) {
	for _, tt := range numericPowTests {
		actual, err := numericPow(tt.x, tt.y)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, numericAsString(tt.x), "**", numericAsString(tt.y))
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, numericAsString(tt.x), numericAsString(tt.y))
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "(", numericAsString(tt.x), "**", numericAsString(tt.y), ")")
			}
		}
	}
}

var numericIntDivTests = []struct {
	expect *big.Int
	err    error
	x, y   *big.Int
}{
	{numericValue(3), nil, numericValue(6), numericValue(2)},
	{numericValue(-3), nil, numericValue(-6), numericValue(2)},
	{numericValue(-3), nil, numericValue(6), numericValue(-2)},
	{numericValue(3), nil, numericValue(-6), numericValue(-2)},
	{numeric("0"), nil, numericValue(1), numericValue(3)},
	{numeric("33333333333333333333333333333"), nil, numericMaxValue(), numericValue(3)},
	{numeric("-33333333333333333333333333333"), nil, numericMinValue(), numericValue(3)},
	{numeric("49999999999999999999999999999"), nil, numericMaxValue(), numericValue(2)},
	{numeric("-49999999999999999999999999999"), nil, numericMinValue(), numericValue(2)},
	{numeric("99999999999999999999999999999"), nil, numericMaxValue(), numericValue(1)},
	{numeric("-99999999999999999999999999999"), nil, numericMaxValue(), numericValue(-1)},
	{numeric("-99999999999999999999999999999"), nil, numericMinValue(), numericValue(1)},
	{numeric("99999999999999999999999999999"), nil, numericMinValue(), numericValue(-1)},
	{numericValue(2), nil, numericValue(5), numeric("2.3")},
	{numericValue(-2), nil, numericValue(-5), numeric("2.3")},
	{numericValue(-2), nil, numericValue(5), numeric("-2.3")},
	{numericValue(2), nil, numericValue(-5), numeric("-2.3")},
	{numericValue(2), nil, numeric("5.2"), numericValue(2)},

	{nil, divisionByZero{}, numericValue(1), numericValue(0)},
	{nil, numericOverflow{}, numericMaxValue(), numeric("0.3")},
	{nil, numericOverflow{}, numericMinValue(), numeric("0.3")},
	{nil, numericOverflow{}, numeric("1e20"), numeric("1e-9")},
	{nil, numericOverflow{}, numeric("1e20"), numeric("-1e-9")},
	{nil, numericOverflow{}, numeric("-1e20"), numeric("1e-9")},
	{nil, numericOverflow{}, numeric("-1e20"), numeric("-1e-9")},
}

func TestNumericIntDiv(t *testing.T) {
	for _, tt := range numericIntDivTests {
		actual, err := numericIntDiv(tt.x, tt.y)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, numericAsString(tt.x), "/", numericAsString(tt.y))
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, numericAsString(tt.x), numericAsString(tt.y))
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "(", numericAsString(tt.x), "/", numericAsString(tt.y), ")")
			}
		}
	}
}

var numericRoundTests = []struct {
	expect       *big.Int
	err          error
	value        *big.Int
	digits       int64
	awayFromZero bool
}{
	// ROUND
	{numeric("999"), nil, numeric("999.1"), 0, true},
	{numeric("1000"), nil, numeric("999.9"), 0, true},
	{numeric("-999"), nil, numeric("-999.1"), 0, true},
	{numeric("-1000"), nil, numeric("-999.9"), 0, true},
	{numeric("999.11"), nil, numeric("999.111"), 2, true},
	{numeric("999.11"), nil, numeric("999.114"), 2, true},
	{numeric("999.12"), nil, numeric("999.115"), 2, true},
	{numeric("999.12"), nil, numeric("999.119"), 2, true},
	{numeric("999.119"), nil, numeric("999.119"), 3, true},
	{numeric("999.1"), nil, numeric("999.119"), 1, true},
	{numeric("1000"), nil, numeric("999.119"), -2, true},
	{numeric("900"), nil, numeric("919.119"), -2, true},
	{numeric("1000"), nil, numeric("999.119"), -3, true},
	{numeric("0"), nil, numeric("999.119"), -4, true},
	{numeric("-999.11"), nil, numeric("-999.111"), 2, true},
	{numeric("-999.11"), nil, numeric("-999.114"), 2, true},
	{numeric("-999.12"), nil, numeric("-999.115"), 2, true},
	{numeric("-999.12"), nil, numeric("-999.119"), 2, true},
	{numeric("-999.119"), nil, numeric("-999.119"), 3, true},
	{numeric("-999.1"), nil, numeric("-999.119"), 1, true},
	{numeric("-1000"), nil, numeric("-999.119"), -2, true},
	{numeric("-900"), nil, numeric("-919.119"), -2, true},
	{numeric("-1000"), nil, numeric("-999.119"), -3, true},
	{numeric("0"), nil, numeric("-999.119"), -4, true},
	{numeric("11111111111111111111111111110"), nil, numeric("11111111111111111111111111111.111111111"), -1, true},
	{numeric("-11111111111111111111111111110"), nil, numeric("-11111111111111111111111111111.111111111"), -1, true},
	{numeric("11111111111111111111111111120"), nil, numeric("11111111111111111111111111119.111111111"), -1, true},
	{numeric("-11111111111111111111111111120"), nil, numeric("-11111111111111111111111111119.111111111"), -1, true},
	{numericMaxValue(), nil, numericMaxValue(), math.MaxInt64, true},
	{numericMinValue(), nil, numericMinValue(), math.MaxInt64, true},
	{numericValue(0), nil, numericMaxValue(), math.MinInt64, true},
	{numericValue(0), nil, numericMinValue(), math.MinInt64, true},

	// ROUND, with errors
	{nil, numericOverflow{}, numericMaxValue(), 1, true},
	{nil, numericOverflow{}, numericMaxValue(), 0, true},
	{nil, numericOverflow{}, numericMaxValue(), -1, true},
	{nil, numericOverflow{}, numericMinValue(), 1, true},
	{nil, numericOverflow{}, numericMinValue(), 0, true},
	{nil, numericOverflow{}, numericMinValue(), -1, true},

	// TRUNC
	{numeric("999"), nil, numeric("999.123"), 0, false},
	{numeric("-999"), nil, numeric("-999.123"), 0, false},
	{numeric("999.999999999"), nil, numeric("999.999999999"), 9, false},
	{numeric("999.999999999"), nil, numeric("999.999999999"), 100, false},
	{numeric("-999.999999999"), nil, numeric("-999.999999999"), 9, false},
	{numeric("-999.999999999"), nil, numeric("-999.999999999"), 100, false},
	{numericValue(0), nil, numericMaxValue(), -29, false},
	{numericValue(0), nil, numericMaxValue(), -100, false},
	{numericValue(0), nil, numericMinValue(), -29, false},
	{numericValue(0), nil, numericMinValue(), -100, false},
	{numeric("99999999999999999999999999999.99"), nil, numericMaxValue(), 2, false},
	{numeric("-99999999999999999999999999999.99"), nil, numericMinValue(), 2, false},
	{numeric("99999999999999999999999999999.999999999"), nil, numericMaxValue(), 10, false},
	{numeric("-99999999999999999999999999999.999999999"), nil, numericMinValue(), 10, false},
	{numeric("999.99999999"), nil, numeric("999.999999999"), 8, false},
	{numeric("999.9999999"), nil, numeric("999.999999999"), 7, false},
	{numeric("999.999999"), nil, numeric("999.999999999"), 6, false},
	{numeric("999.99999"), nil, numeric("999.999999999"), 5, false},
	{numeric("999.9999"), nil, numeric("999.999999999"), 4, false},
	{numeric("999.999"), nil, numeric("999.999999999"), 3, false},
	{numeric("999.99"), nil, numeric("999.999999999"), 2, false},
	{numeric("999.9"), nil, numeric("999.999999999"), 1, false},
	{numeric("-999.9"), nil, numeric("-999.999999999"), 1, false},
	{numeric("99999999999999999999999999990"), nil, numericMaxValue(), -1, false},
	{numeric("99999999999999999999999900000"), nil, numericMaxValue(), -5, false},
	{numeric("99999999999999999990000000000"), nil, numericMaxValue(), -10, false},
	{numeric("99999999900000000000000000000"), nil, numericMaxValue(), -20, false},
	{numeric("90000000000000000000000000000"), nil, numericMaxValue(), -28, false},
	{numeric("-90000000000000000000000000000"), nil, numericMinValue(), -28, false},
	{numericMaxValue(), nil, numericMaxValue(), math.MaxInt64, false},
	{numericMinValue(), nil, numericMinValue(), math.MaxInt64, false},
	{numericValue(0), nil, numericMaxValue(), math.MinInt64, false},
	{numericValue(0), nil, numericMinValue(), math.MinInt64, false},
}

func TestNumericRound(t *testing.T) {
	for _, tt := range numericRoundTests {
		actual, err := numericRound(tt.value, tt.digits, tt.awayFromZero)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, "round(", numericAsString(tt.value), ",", tt.digits, ",", tt.awayFromZero, ")")
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, "round(", numericAsString(tt.value), ",", tt.digits, ",", tt.awayFromZero, ")")
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "round(", numericAsString(tt.value), ",", tt.digits, ",", tt.awayFromZero, ")")
			}
		}
	}
}

var numericCeilTests = []struct {
	expect *big.Int
	err    error
	value  *big.Int
}{
	{numeric("999"), nil, numeric("999")},
	{numeric("1000"), nil, numeric("999.1")},
	{numeric("1000"), nil, numeric("999.9")},
	{numeric("-999"), nil, numeric("-999")},
	{numeric("-999"), nil, numeric("-999.1")},
	{numeric("-999"), nil, numeric("-999.9")},
	{numeric("1"), nil, numeric("0.999999999")},
	{numeric("0"), nil, numeric("-0.999999999")},
	{numericValue(0), nil, numericValue(0)},
	{numeric("-99999999999999999999999999999"), nil, numericMinValue()},

	{nil, numericOverflow{}, numericMaxValue()},
	{nil, numericOverflow{}, numeric("99999999999999999999999999999.1")},
}

func TestNumericCeil(t *testing.T) {
	for _, tt := range numericCeilTests {
		actual, err := numericCeil(tt.value)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, "ceil(", numericAsString(tt.value), ")")
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, "ceil(", numericAsString(tt.value), ")")
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "ceil(", numericAsString(tt.value), ")")
			}
		}
	}
}

var numericFloorTests = []struct {
	expect *big.Int
	err    error
	value  *big.Int
}{

	{numeric("999"), nil, numeric("999")},
	{numeric("999"), nil, numeric("999.1")},
	{numeric("999"), nil, numeric("999.9")},
	{numeric("-999"), nil, numeric("-999")},
	{numeric("-1000"), nil, numeric("-999.1")},
	{numeric("-1000"), nil, numeric("-999.9")},
	{numeric("0"), nil, numeric("0.999999999")},
	{numeric("-1"), nil, numeric("-0.999999999")},
	{numericValue(0), nil, numericValue(0)},
	{numeric("99999999999999999999999999999"), nil, numericMaxValue()},

	{nil, numericOverflow{}, numericMinValue()},
	{nil, numericOverflow{}, numeric("-99999999999999999999999999999.1")},
}

func TestNumericFloor(t *testing.T) {
	for _, tt := range numericFloorTests {
		actual, err := numericFloor(tt.value)
		if tt.err != nil {
			if err == nil {
				t.Error("no error (", numericAsString(actual), ")", tt.err, "floor(", numericAsString(tt.value), ")")
			} else if err.Error() != tt.err.Error() {
				t.Error(err.Error(), tt.err, "floor(", numericAsString(tt.value), ")")
			}
		} else {
			if tt.expect.Cmp(actual) != 0 {
				t.Error(numericAsString(actual), "!=", numericAsString(tt.expect), "floor(", numericAsString(tt.value), ")")
			}
		}
	}
}
