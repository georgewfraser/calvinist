package exec

import (
	"math"
	"math/big"
	"strconv"
	"time"

	"github.com/georgewfraser/calvinist/opt"
)

//go:generate go run ../gen
//go:generate go fmt node.gen.go

type Slot int

type Node interface {
	Execute(Frame) interface{}
}

type (
	Literal struct {
		Value interface{}
	}

	Get struct {
		Slot
	}

	Call struct {
		Fn      opt.Function
		Args    []Node
		Types   []opt.Type
		Returns opt.Type
	}

	Cast struct {
		Value    Node
		From, To opt.Type
	}
)

func (node Literal) Execute(frame Frame) interface{} {
	return node.Value
}

func (node Get) Execute(frame Frame) interface{} {
	return frame.Get(node.Slot)
}

func (node Call) FN_IS_NULL(frame Frame) interface{} {
	input := node.Args[0].Execute(frame)
	return input == nil
}

func parseInt(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 0)
	if err != nil {
		panic(err)
	}
	return i
}

func parseFloat(s string) float64 {
	i, err := strconv.ParseFloat(s, 0)
	if err != nil {
		panic(err)
	}
	return i
}

func parseBool(s string) bool {
	i, err := strconv.ParseBool(s)
	if err != nil {
		panic(err)
	}
	return i
}

func boolToInt(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

func dateToTime(d time.Time) time.Time {
	return d
}

func timeToDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func parseTime(s string) time.Time {
	// TODO make this match the C++ reference implementation
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func formatTime(t time.Time) string {
	// TODO make this match the C++ reference implementation
	return t.Format(time.RFC3339)
}

func FN_UNARY_MINUS_NUMERIC(value *big.Int) *big.Int {
	return new(big.Int).Neg(value)
}
func FN_MULTIPLY_NUMERIC(left, right *big.Int) *big.Int {
	// (left * 1e9 ) * (right * 1e9 ) = left * right * 1e18
	prod := new(big.Int)
	prod.Mul(left, right)
	prod.Div(prod, big.NewInt(1e9))
	return prod
}
func FN_DIVIDE_NUMERIC(left, right *big.Int) *big.Int {
	// (left * 1e9 ) / (right * 1e9 ) = left / right
	quot := big.NewInt(1e9)
	quot.Mul(quot, left)
	quot.Div(quot, right)
	return quot
}
func FN_ADD_NUMERIC(left, right *big.Int) *big.Int {
	return new(big.Int).Add(left, right)
}
func FN_SUBTRACT_NUMERIC(left, right *big.Int) *big.Int {
	return new(big.Int).Sub(left, right)
}
func FN_ABS_NUMERIC(value *big.Int) *big.Int {
	return new(big.Int).Abs(value)
}
func FN_ABS_INT64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
func FN_ABS_DOUBLE(value float64) float64 {
	return math.Abs(value)
}
func FN_SIGN_NUMERIC(value *big.Int) int {
	return value.Sign()
}
