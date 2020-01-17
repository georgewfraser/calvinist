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

type unaryOperator struct {
	Type   opt.Type
	Return string
}

type binaryOperator struct {
	Type   opt.Type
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
	UnaryOperators  map[opt.Function][]unaryOperator
	BinaryOperators map[opt.Function][]binaryOperator
	Function2       map[opt.Function][]function2
	Function3       map[opt.Function][]function3
	FunctionN       map[opt.Function][]functionN
}{
	UnaryOperators: map[opt.Function][]unaryOperator{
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

		opt.FN_UNIX_DATE: {
			{opt.DATE, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 86400000"}},

		opt.FN_UNIX_SECONDS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds() / 1000"}},

		opt.FN_UNIX_MILLIS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Milliseconds()"}},

		opt.FN_UNIX_MICROS_FROM_TIMESTAMP: {
			{opt.TIMESTAMP, "return x.Sub(time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)).Microseconds()"}},
	},
	BinaryOperators: map[opt.Function][]binaryOperator{
		opt.FN_ADD: {
			{opt.INT64, "return x + y"},
			{opt.DOUBLE, "return x + y"},
			{opt.NUMERIC, "return new(big.Int).Add(x, y)"}},

		opt.FN_SUBTRACT: {
			{opt.INT64, "return x - y"},
			{opt.DOUBLE, "return x - y"},
			{opt.NUMERIC, "return new(big.Int).Sub(x, y)"}},

		opt.FN_DIVIDE: {
			{opt.DOUBLE, "return x / y"},
			{opt.NUMERIC, "one := big.NewInt(1e9); one.Mul(one, x); one.Div(one, y); return one"}},

		opt.FN_MULTIPLY: {
			{opt.INT64, "return x * y"},
			{opt.DOUBLE, "return x * y"},
			{opt.NUMERIC, "prod := new(big.Int); prod.Mul(x, y); prod.Div(prod, big.NewInt(1e9)); return prod"}},

		opt.FN_BITWISE_OR: {
			{opt.INT64, "return x | y"}},

		opt.FN_BITWISE_XOR: {
			{opt.INT64, "return x ^ y"}},

		opt.FN_BITWISE_AND: {
			{opt.INT64, "return x & y"}},

		opt.FN_EQUAL: {
			{opt.INT64, "return x == y"},
			{opt.BOOL, "return x == y"},
			{opt.DOUBLE, "return x == y"},
			{opt.STRING, "return x == y"},
			{opt.BYTES, "return bytes.Equal(x, y)"},
			{opt.DATE, "return x.Equal(y)"},
			{opt.TIMESTAMP, "return x.Equal(y)"},
			{opt.ENUM, "return x == y"},
			{opt.NUMERIC, "return x.Cmp(y) == 0"}},

		opt.FN_NOT_EQUAL: {
			{opt.INT64, "return x != y"},
			{opt.BOOL, "return x != y"},
			{opt.DOUBLE, "return x != y"},
			{opt.STRING, "return x != y"},
			{opt.BYTES, "return !bytes.Equal(x, y)"},
			{opt.DATE, "return !x.Equal(y)"},
			{opt.TIMESTAMP, "return !x.Equal(y)"},
			{opt.ENUM, "return x != y"},
			{opt.NUMERIC, "return x.Cmp(y) != 0"}},

		opt.FN_LESS: {
			{opt.INT64, "return x < y"},
			{opt.BOOL, "return !x && y"},
			{opt.DOUBLE, "return x < y"},
			{opt.STRING, "return x < y"},
			{opt.BYTES, "return bytes.Compare(x, y) < 0"},
			{opt.DATE, "return x.Before(y)"},
			{opt.TIMESTAMP, "return x.Before(y)"},
			{opt.ENUM, "return x < y"},
			{opt.NUMERIC, "return x.Cmp(y) < 0"}},

		opt.FN_LESS_OR_EQUAL: {
			{opt.INT64, "return x <= y"},
			{opt.BOOL, "return !x || y"},
			{opt.DOUBLE, "return x <= y"},
			{opt.STRING, "return x <= y"},
			{opt.BYTES, "return bytes.Compare(x, y) <= 0"},
			{opt.DATE, "return x.Before(y) || x.Equal(y)"},
			{opt.TIMESTAMP, "return x.Before(y) || x.Equal(y)"},
			{opt.ENUM, "return x <= y"},
			{opt.NUMERIC, "return x.Cmp(y) <= 0"}},

		opt.FN_GREATER_OR_EQUAL: {
			{opt.INT64, "return x >= y"},
			{opt.BOOL, "return x || !y"},
			{opt.DOUBLE, "return x >= y"},
			{opt.STRING, "return x >= y"},
			{opt.BYTES, "return bytes.Compare(x, y) >= 0"},
			{opt.DATE, "return x.After(y) || x.Equal(y)"},
			{opt.TIMESTAMP, "return x.After(y) || x.Equal(y)"},
			{opt.ENUM, "return x >= y"},
			{opt.NUMERIC, "return x.Cmp(y) >= 0"}},

		opt.FN_GREATER: {
			{opt.INT64, "return x > y"},
			{opt.BOOL, "return x && !y"},
			{opt.DOUBLE, "return x > y"},
			{opt.STRING, "return x > y"},
			{opt.BYTES, "return bytes.Compare(x, y) > 0"},
			{opt.DATE, "return x.After(y)"},
			{opt.TIMESTAMP, "return x.After(y)"},
			{opt.ENUM, "return x > y"},
			{opt.NUMERIC, "return x.Cmp(y) > 0"}},
	},
	Function2: map[opt.Function][]function2{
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
	},
}

const fileTemplate = `// Code generated by ./gen; DO NOT EDIT.
package exec 

import (
	"bytes"
	"math/big"
	"math/bits"
	"time"

	"github.com/georgewfraser/calvinist/opt"
)

// Unary operators 
{{range $function, $signatures := $.UnaryOperators}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.Type}}(frame Frame) interface{} {
	xOrNil := node.Args[0].Execute(frame)
	if xOrNil == nil {
		return nil
	}
	x := xOrNil.({{$signature.Type.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// Binary operators 
{{range $function, $signatures := $.BinaryOperators}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.Type}}(frame Frame) interface{} {
	xOrNil, yOrNil := node.Args[0].Execute(frame), node.Args[1].Execute(frame)
	if xOrNil == nil || yOrNil == nil {
		return nil
	}
	x, y := xOrNil.({{$signature.Type.Name}}), yOrNil.({{$signature.Type.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// Two-argument functions 
{{range $function, $signatures := $.Function2}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}(frame Frame) interface{} {
	xOrNil, yOrNil := node.Args[0].Execute(frame), node.Args[1].Execute(frame)
	if xOrNil == nil || yOrNil == nil {
		return nil
	}
	x, y := xOrNil.({{$signature.X.Name}}), yOrNil.({{$signature.Y.Name}})
	{{$signature.Return}}
}
{{end}}
{{end}}

// Three-argument functions 
{{range $function, $signatures := $.Function3}}
{{range $index, $signature := $signatures}}
func (node Call) {{$function}}_{{$signature.X}}(frame Frame) interface{} {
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
func (node Call) {{$function}}_{{$signature.Type}}(frame Frame) interface{} {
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
	switch node.Function {

	// Unary operators

	{{range $function, $signatures := $.UnaryOperators -}} 
	case opt.{{$function}}:
		switch node.Types[0] {
		{{range $index, $signature := $signatures -}}
		case opt.{{$signature.Type}}: return node.{{$function}}_{{$signature.Type}}(frame)
		{{end -}}
		default: panic(node.Types[0])
		}
	{{end}}
	// Binary operators
	{{range $function, $signatures := $.BinaryOperators}}
	case opt.{{$function}}:
		switch node.Types[0] {
		{{range $index, $signature := $signatures -}}
		case opt.{{$signature.Type}}: return node.{{$function}}_{{$signature.Type}}(frame)
		{{end -}}
		default: panic(node.Types[0])
		}
	{{end}}
	// 2-argument functions
	{{range $function, $signatures := $.Function2}}
	case opt.{{$function}}:
		switch node.Types[0] {
		{{range $index, $signature := $signatures -}}
		case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
		{{end -}}
		default: panic(node.Types[0])
		}
	{{end}}
	// 3-argument functions
	{{range $function, $signatures := $.Function3}}
	case opt.{{$function}}:
		switch node.Types[0] {
		{{range $index, $signature := $signatures -}}
		case opt.{{$signature.X}}: return node.{{$function}}_{{$signature.X}}(frame)
		{{end -}}
		default: panic(node.Types[0])
		}
	{{end}}
	// N-argument functions
	{{range $function, $signatures := $.FunctionN}}
	case opt.{{$function}}:
		switch node.Types[0] {
		{{range $index, $signature := $signatures -}}
		case opt.{{$signature.Type}}: return node.{{$function}}_{{$signature.Type}}(frame)
		{{end -}}
		default: panic(node.Types[0])
		}
	{{end}}
	default: panic(node.Function)
	}
}
`
