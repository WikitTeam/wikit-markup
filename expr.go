package wikitm

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// [[#expr]]. Shunting-yard to postfix, and like Wikidot it never checks
// operands and operators alternate. So "2 3 +" is happily 5, while "3 <> 3"
// fails at eval time.

type exprToken struct {
	kind  byte // 'n' number, 'c' constant, 'f' function, 'o' operator, 'u' unary operator, '(' or ')' or ','
	num   float64
	text  string
	nargs int // for functions: how many arguments
}

var (
	exprNumber = regexp.MustCompile(`^(?:[0-9]+\.?[0-9]*|\.[0-9]+)`)
	exprName   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*`)
)

// binary ops -> precedence. ^ is right assoc, rest left
var exprOps = map[string]int{
	"||": 1, "&&": 2,
	"==": 3, "!=": 3,
	"<": 4, ">": 4, "<=": 4, ">=": 4,
	"+": 5, "-": 5,
	"*": 6, "/": 6, "%": 6,
	"^": 7,
}

// higher than everything, "-2^2" is 4
const unaryPrecedence = 8

// shown instead of the result
type exprError string

// number, true/false, an error message, or "" if empty
func evalExpr(src string) string {
	v, err := exprValueOf(src)
	if err != "" {
		return string(err)
	}
	return v.String()
}

type exprValue struct {
	num    float64
	isBool bool
	empty  bool
}

func (v exprValue) String() string {
	switch {
	case v.empty:
		return ""
	case v.isBool && v.num != 0:
		return "true"
	case v.isBool:
		return "false"
	}
	return phpFloat(v.num)
}

func (v exprValue) truthy() bool { return !v.empty && v.num != 0 }

func exprValueOf(src string) (exprValue, exprError) {
	postfix, err := toPostfix(strings.TrimSpace(src))
	if err != "" {
		return exprValue{}, err
	}
	return evalPostfix(postfix)
}

func toPostfix(s string) ([]exprToken, exprError) {
	var out, stack []exprToken
	var prev *exprToken // the token read before, nil at the start
	push := func(t exprToken) { prev = &t }
	expectsOperand := func() bool {
		return prev == nil || prev.kind == 'o' || prev.kind == 'u' || prev.kind == '(' || prev.kind == ','
	}
	popOps := func(prec int, rightAssoc bool) {
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			var tp int
			switch top.kind {
			case 'u':
				tp = unaryPrecedence
			case 'o':
				tp = exprOps[top.text]
			default:
				return
			}
			if tp > prec || (tp == prec && !rightAssoc) {
				out = append(out, top)
				stack = stack[:len(stack)-1]
				continue
			}
			return
		}
	}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '.' || (c >= '0' && c <= '9'):
			m := exprNumber.FindString(s[i:])
			if m == "" { // a lone "."
				return nil, exprError("syntax error near `" + s[i:] + "`")
			}
			n, _ := strconv.ParseFloat(strings.TrimSuffix(m, "."), 64)
			t := exprToken{kind: 'n', num: n}
			out = append(out, t)
			push(t)
			i += len(m)
		case exprName.MatchString(s[i:]):
			m := exprName.FindString(s[i:])
			i += len(m)
			if i < len(s) && s[i] == '(' {
				t := exprToken{kind: 'f', text: m}
				stack = append(stack, t)
				push(t)
				continue
			}
			t := exprToken{kind: 'c', text: m}
			out = append(out, t)
			push(t)
		case c == '(':
			if prev != nil && (prev.kind == 'n' || prev.kind == 'c' || prev.kind == ')') {
				// implicit *, "2(3)" is 6
				popOps(exprOps["*"], false)
				stack = append(stack, exprToken{kind: 'o', text: "*"})
			}
			if prev != nil && prev.kind == 'f' {
				stack[len(stack)-1].nargs = 1
			}
			t := exprToken{kind: '('}
			stack = append(stack, t)
			push(t)
			i++
		case c == ')' || c == ',':
			for len(stack) > 0 && stack[len(stack)-1].kind != '(' {
				out = append(out, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 0 {
				if c == ',' {
					return nil, "parser error: missing token `(` or misplaced token `,`"
				}
				return nil, "parser error: unexpected token `)`"
			}
			if c == ',' {
				if len(stack) < 2 || stack[len(stack)-2].kind != 'f' {
					return nil, "parser error: missing token `(` or misplaced token `,`"
				}
				stack[len(stack)-2].nargs++
				t := exprToken{kind: ','}
				push(t)
				i++
				continue
			}
			stack = stack[:len(stack)-1] // the "("
			if len(stack) > 0 && stack[len(stack)-1].kind == 'f' {
				f := stack[len(stack)-1]
				if prev != nil && prev.kind == '(' {
					f.nargs = 0
				}
				out = append(out, f)
				stack = stack[:len(stack)-1]
			}
			t := exprToken{kind: ')'}
			push(t)
			i++
		default:
			op := ""
			for _, o := range []string{"||", "&&", "==", "!=", "<=", ">="} {
				if strings.HasPrefix(s[i:], o) {
					op = o
					break
				}
			}
			if op == "" && strings.IndexByte("+-*/%^<>!", c) >= 0 {
				op = string(c)
			}
			if op == "" {
				return nil, exprError("syntax error near `" + s[i:] + "`")
			}
			i += len(op)
			if expectsOperand() && (op == "-" || op == "+" || op == "!") {
				t := exprToken{kind: 'u', text: op}
				stack = append(stack, t)
				push(t)
				continue
			}
			if op == "!" {
				return nil, exprError("syntax error near `" + s[i-1:] + "`")
			}
			popOps(exprOps[op], op == "^")
			t := exprToken{kind: 'o', text: op}
			stack = append(stack, t)
			push(t)
		}
	}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.kind == '(' || top.kind == 'f' {
			return nil, "parser error: incorrect nesting of `(` and `)`"
		}
		out = append(out, top)
	}
	return out, ""
}

func evalPostfix(postfix []exprToken) (exprValue, exprError) {
	var stack []exprValue
	pop := func() exprValue {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v
	}
	tooFew := func(op string, want int) exprError {
		return exprError("run-time error: too few parameters for operator \"" + op + "\" (" +
			strconv.Itoa(want) + " -> " + strconv.Itoa(len(stack)) + ")")
	}
	for _, t := range postfix {
		switch t.kind {
		case 'n':
			stack = append(stack, exprValue{num: t.num})
		case 'c':
			switch t.text {
			case "true":
				stack = append(stack, exprValue{num: 1, isBool: true})
			case "false":
				stack = append(stack, exprValue{isBool: true})
			default:
				return exprValue{}, exprError(`run-time error: undefined constant "` + t.text + `"`)
			}
		case 'f':
			if len(stack) < t.nargs {
				return exprValue{}, tooFew(t.text, t.nargs)
			}
			args := make([]float64, t.nargs)
			for k := t.nargs - 1; k >= 0; k-- {
				args[k] = pop().num
			}
			v, ok := exprCall(t.text, args)
			if !ok {
				return exprValue{}, exprError(`run-time error: undefined function "` + t.text + `"`)
			}
			stack = append(stack, exprValue{num: v})
		case 'u':
			if len(stack) < 1 {
				return exprValue{}, tooFew(t.text, 1)
			}
			v := pop()
			switch t.text {
			case "-":
				v = exprValue{num: -v.num}
			case "+":
				v = exprValue{num: v.num}
			case "!":
				v = exprValue{num: boolNum(!v.truthy())}
			}
			stack = append(stack, v)
		case 'o':
			if len(stack) < 2 {
				return exprValue{}, tooFew(t.text, 2)
			}
			b, a := pop(), pop()
			v, err := exprBinary(t.text, a, b)
			if err != "" {
				return exprValue{}, err
			}
			stack = append(stack, v)
		}
	}
	switch len(stack) {
	case 0:
		return exprValue{empty: true}, ""
	case 1:
		return stack[0], ""
	}
	return exprValue{}, "run-time error: too many values in the stack"
}

func exprBinary(op string, a, b exprValue) (exprValue, exprError) {
	num := func(n float64) exprValue { return exprValue{num: n} }
	truth := func(t bool) exprValue { return exprValue{num: boolNum(t), isBool: true} }
	// PHP quirk. if either side is a bool both get compared as bools,
	// "2 < 3 < 4" ends up false
	x, y := a.num, b.num
	if a.isBool || b.isBool {
		x, y = boolNum(a.truthy()), boolNum(b.truthy())
	}
	switch op {
	case "+":
		return num(a.num + b.num), ""
	case "-":
		return num(a.num - b.num), ""
	case "*":
		return num(a.num * b.num), ""
	case "/":
		if b.num == 0 {
			return exprValue{}, "run-time error: division by zero"
		}
		return num(a.num / b.num), ""
	case "%":
		d := int64(b.num)
		if d == 0 {
			return exprValue{}, "run-time error: division by zero"
		}
		return num(float64(int64(a.num) % d)), ""
	case "^":
		return num(math.Pow(a.num, b.num)), ""
	case "==":
		return truth(x == y), ""
	case "!=":
		return truth(x != y), ""
	case "<":
		return truth(x < y), ""
	case ">":
		return truth(x > y), ""
	case "<=":
		return truth(x <= y), ""
	case ">=":
		return truth(x >= y), ""
	case "&&":
		return truth(a.truthy() && b.truthy()), ""
	case "||":
		return truth(a.truthy() || b.truthy()), ""
	}
	return exprValue{}, exprError("syntax error near `" + op + "`")
}

func exprCall(name string, args []float64) (float64, bool) {
	switch name {
	case "abs":
		if len(args) == 1 {
			return math.Abs(args[0]), true
		}
	case "min", "max":
		if len(args) == 0 {
			return 0, true
		}
		r := args[0]
		for _, a := range args[1:] {
			if (name == "min") == (a < r) {
				r = a
			}
		}
		return r, true
	}
	return 0, false
}

func boolNum(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// PHP float echo, precision=12: 0.333333333333, 1.0E+20, 1.0E-6
func phpFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	s := strconv.FormatFloat(v, 'g', 12, 64)
	mant, exp, ok := strings.Cut(s, "e")
	if !ok {
		return s
	}
	if !strings.Contains(mant, ".") {
		mant += ".0"
	}
	sign := exp[:1]
	digits := strings.TrimLeft(exp[1:], "0")
	return mant + "E" + sign + digits
}
