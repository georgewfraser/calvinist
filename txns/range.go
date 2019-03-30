package txns

import (
	"github.com/Azure/golua/lua"
)

// Range stores a range of keys.
type Range struct {
	Table        string
	Since, Until lua.Value
}

// Less checks if x < y
func Less(x, y lua.Value) bool {
	switch x := x.(type) {
	case lua.Nil:
		switch y := y.(type) {
		case lua.Nil:
			return false
		case lua.Bool, lua.Int, lua.Float, lua.String:
			return true
		default:
			panic("can't compare" + y.Type().String())
		}
	case lua.Bool:
		switch y := y.(type) {
		case lua.Nil:
			return false
		case lua.Bool:
			return bool(!x && y)
		case lua.Int, lua.Float, lua.String:
			return true
		default:
			panic("can't compare" + y.Type().String())
		}
	case lua.Int:
		switch y := y.(type) {
		case lua.Nil, lua.Bool:
			return false
		case lua.Int:
			return x < y
		case lua.Float, lua.String:
			return true
		default:
			panic("can't compare" + y.Type().String())
		}
	case lua.Float:
		switch y := y.(type) {
		case lua.Nil, lua.Bool, lua.Int:
			return false
		case lua.Float:
			return x < y
		case lua.String:
			return true
		default:
			panic("can't compare" + y.Type().String())
		}
	case lua.String:
		switch y := y.(type) {
		case lua.Nil, lua.Bool, lua.Int, lua.Float:
			return false
		case lua.String:
			return x < y
		default:
			panic("can't compare" + y.Type().String())
		}
	default:
		panic("can't compare" + x.Type().String())
	}
}

// LessEq checks if x <= y
func LessEq(x, y lua.Value) bool {
	return Less(x, y) || x == y
}

// Overlaps checks if two ranges [x.Since, x.Until) and [y.Since, y.Until) overlap.
func (x Range) Overlaps(y Range) bool {
	return x.Table == y.Table && Less(x.Since, y.Until) && Less(y.Since, x.Until)
}

// Overlaps checks if any pair of ranges overlaps
func Overlaps(xs, ys []Range) bool {
	// TODO this can be sped up by sorting both sides
	for _, x := range xs {
		for _, y := range ys {
			if x.Overlaps(y) {
				return true
			}
		}
	}
	return false
}
