package exec

import (
	"math"
	"math/big"
)

// NOTE:
// ZetaSQL includes a type NUMERIC that is intended to be represented as a 128-bit integer,
// which itself represents a decimal number with 38 digits of precision and 9 digits of scale.
// Here, we are simulating this idea using big.Int.
// This should be correct, but it is not very efficient.
// Ideally this will be replaced by an optimized, fixed 128-bit representation.

func numericZero() *big.Int {
	return big.NewInt(0)
}

func numericMaxValue() *big.Int {
	max := big.NewInt(10)
	max.Exp(max, big.NewInt(38), nil)
	max.Sub(max, big.NewInt(1))
	return max
}

func numericMinValue() *big.Int {
	max := big.NewInt(10)
	max.Exp(max, big.NewInt(38), nil)
	max.Neg(max)
	max.Add(max, big.NewInt(1))
	return max
}

func numericMul(x, y *big.Int) (*big.Int, error) {
	var prod big.Int
	prod.Mul(x, y)
	if overflows(&prod, 38+9) {
		return nil, numericOverflow{}
	}
	fixScale(&prod)
	return &prod, nil
}

func fixScale(prod *big.Int) {
	var scale, scaleDiv2, one, rem big.Int
	scale.SetInt64(1e9)
	scaleDiv2.SetInt64(1e9 / 2)
	one.SetInt64(1)
	prod.QuoRem(prod, &scale, &rem)
	// Round away from 0
	rem.Abs(&rem)
	if prod.Sign() == 1 && rem.Cmp(&scaleDiv2) >= 0 {
		prod.Add(prod, &one)
	}
	if prod.Sign() == -1 && rem.Cmp(&scaleDiv2) >= 0 {
		prod.Sub(prod, &one)
	}
}

func overflows(value *big.Int, exp int64) bool {
	var max, digits big.Int
	max.SetInt64(10)
	digits.SetInt64(exp)
	max.Exp(&max, &digits, nil)
	if value.Cmp(&max) >= 0 {
		return true
	}
	max.Neg(&max)
	if value.Cmp(&max) <= 0 {
		return true
	}
	return false
}

func numericDiv(x, y *big.Int) (*big.Int, error) {
	var zero big.Int
	if y.Cmp(&zero) == 0 {
		return nil, divisionByZero{}
	}
	var scale, quot, rem big.Int
	scale.SetInt64(1e9)
	quot.Set(&scale)
	quot.Mul(&quot, x)
	quot.QuoRem(&quot, y, &rem)
	// Round away from zero
	var absY, one, two big.Int
	one.SetInt64(1)
	two.SetInt64(2)
	absY.Abs(y)
	rem.Abs(&rem)
	rem.Mul(&rem, &two)
	if quot.Sign() == 1 && rem.Cmp(&absY) >= 0 {
		quot.Add(&quot, &one)
	}
	if quot.Sign() == -1 && rem.Cmp(&absY) >= 0 {
		quot.Sub(&quot, &one)
	}
	// Check overflow
	if overflows(&quot, 38) {
		return nil, numericOverflow{}
	}
	return &quot, nil
}

func numericIntDiv(x, y *big.Int) (*big.Int, error) {
	var zero big.Int
	if y.Cmp(&zero) == 0 {
		return nil, divisionByZero{}
	}
	var value big.Int
	value.Quo(x, y)
	value.Mul(&value, big.NewInt(1e9))
	if value.Cmp(numericMinValue()) < 0 || value.Cmp(numericMaxValue()) > 0 {
		return nil, numericOverflow{}
	}
	return &value, nil
}

func numericMod(x, y *big.Int) (*big.Int, error) {
	var zero big.Int
	if y.Cmp(&zero) == 0 {
		return nil, divisionByZero{}
	}
	var value big.Int
	value.Mod(x, y)
	return &value, nil
}

func numericRound(value *big.Int, digits int64, awayFromZero bool) (*big.Int, error) {
	value = new(big.Int).Set(value)
	// Rounding beyond the max number of supported fractional digits has no effect.
	if digits >= 9 {
		return value, nil
	}
	// Rounding all digits away results in zero.
	if digits <= -29 {
		return new(big.Int), nil
	}
	truncFactor := new(big.Int).Exp(big.NewInt(10), big.NewInt(9-digits), nil)
	if awayFromZero {
		roundingTerm := new(big.Int).Div(truncFactor, big.NewInt(2))
		if value.Sign() < 0 {
			roundingTerm.Neg(roundingTerm)
		}
		value.Add(value, roundingTerm)
		if overflows(value, 38) {
			return nil, numericOverflow{}
		}
	}
	value.Quo(value, truncFactor)
	value.Mul(value, truncFactor)
	if overflows(value, 38) {
		return nil, numericOverflow{}
	}
	return value, nil
}

func numericCeil(value *big.Int) (*big.Int, error) {
	var intPart, fractPart big.Int
	intPart.QuoRem(value, big.NewInt(1e9), &fractPart)
	if fractPart.Cmp(big.NewInt(0)) > 0 {
		intPart.Add(&intPart, big.NewInt(1))
	}
	intPart.Mul(&intPart, big.NewInt(1e9))
	if overflows(&intPart, 38) {
		return nil, numericOverflow{}
	}
	return &intPart, nil
}

func numericFloor(value *big.Int) (*big.Int, error) {
	var intPart, fractPart big.Int
	intPart.QuoRem(value, big.NewInt(1e9), &fractPart)
	if fractPart.Cmp(big.NewInt(0)) < 0 {
		intPart.Sub(&intPart, big.NewInt(1))
	}
	intPart.Mul(&intPart, big.NewInt(1e9))
	if overflows(&intPart, 38) {
		return nil, numericOverflow{}
	}
	return &intPart, nil
}

func numericPow(x, y *big.Int) (*big.Int, error) {
	// Any value raised to a zero power is always one.
	var zero big.Int
	if y.Cmp(&zero) == 0 {
		return big.NewInt(1e9), nil
	}
	// An attempt to raise zero to a negative power results in division by zero.
	if x.Cmp(&zero) == 0 && y.Sign() < 0 {
		return nil, divisionByZero{}
	}
	// Otherwise zero raised to any power is still zero.
	if x.Cmp(&zero) == 0 {
		return &zero, nil
	}
	// If the exponent is negative then we compute the result by raising the
	// reciprocal to the positive exponent, i.e. x^(-n) is computed as (1/x)^n.
	if y.Sign() < 0 {
		x, _ = numericDiv(big.NewInt(1e9), x)
		y = new(big.Int).Neg(y)
		// TODO underflow/overflow?
	}
	// Divide the exponent into integer and fractional parts
	var scale, integerExp, fractExp big.Int
	scale.SetInt64(1e9)
	integerExp.QuoRem(y, &scale, &fractExp)
	// Handle the integer part by repeated exponentiation
	res, err := numericPowInt(x, integerExp.Int64())
	if err != nil {
		return nil, err
	}
	// Handle the fractional part by converting to float64
	if fractExp.Cmp(&zero) != 0 {
		fractPow := numericPowFloat(x, &fractExp)
		res.Mul(res, fractPow)
		res.Div(res, &scale)
	}
	return res, nil
}

func numericPowInt(x *big.Int, n int64) (*big.Int, error) {
	var scale, scaleHalf, scaleSquareHalf big.Int
	scale.SetInt64(1e9)
	scaleHalf.SetInt64(1e9 / 2)
	scaleSquareHalf.SetInt64(1e18 / 2)

	var ret, squared big.Int
	ret.SetInt64(1e9)
	squared.Set(x)
	// We are performing computations with extra digits of precision added. This
	// allows to preserve precision when raising small numbers, like 1.001, to
	// huge powers. We also use extra precision to perform rounding.
	ret.Mul(&ret, &scale)
	squared.Mul(&squared, &scale)

	for ; ; n /= 2 {
		if n%2 != 0 {
			ret.Mul(&ret, &squared)
			ret.Add(&ret, &scaleSquareHalf)
			ret.Div(&ret, &scale)
			ret.Div(&ret, &scale)
			if overflows(&ret, 38+9) {
				return nil, numericOverflow{}
			}
		}
		if n <= 1 {
			break
		}
		squared.Mul(&squared, &squared)
		squared.Add(&squared, &scaleSquareHalf)
		squared.Div(&squared, &scale)
		squared.Div(&squared, &scale)
		if overflows(&ret, 38+9) {
			return nil, numericOverflow{}
		}
	}
	// Round away from zero.
	ret.Add(&ret, &scaleHalf)
	// Remove extra digits of precision that were introduced in the beginning.
	ret.Div(&ret, &scale)
	return &ret, nil
}

func numericPowFloat(x, n *big.Int) *big.Int {
	xFloat := numericAsFloat(x)
	nFloat := numericAsFloat(n)
	powFloat := math.Pow(xFloat, nFloat)
	return floatAsNumeric(powFloat)
}

func numericAsFloat(x *big.Int) float64 {
	var y big.Float
	y.SetInt(x)
	y.Quo(&y, big.NewFloat(1e9))
	f, _ := y.Float64()
	return f
}

func floatAsNumeric(x float64) *big.Int {
	if math.IsInf(x, 0) {
		panic("numeric cannot be infinite")
	}
	if x <= -1e30 || 1e30 <= x {
		panic("numeric out of range")
	}
	intPart := math.Trunc(x)
	fractPart := math.Trunc((x - intPart) * 1e9)
	bigIntPart, _ := big.NewFloat(intPart).Int(nil)
	bigIntPart.Mul(bigIntPart, big.NewInt(1e9))
	bigFractPart, _ := big.NewFloat(fractPart).Int(nil)
	return new(big.Int).Add(bigIntPart, bigFractPart)
}

type numericOverflow struct{}

func (numericOverflow) Error() string { return "numeric overflow" }

type divisionByZero struct{}

func (divisionByZero) Error() string { return "division by zero" }
