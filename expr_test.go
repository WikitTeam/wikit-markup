package wikitm

import "testing"

// from Wikidot, condition/* cases have lots more
func TestEvalExpr(t *testing.T) {
	cases := []struct{ in, want string }{
		{"2+3*4", "14"},
		{"2^3^2", "512"},
		{"-2^2", "4"},
		{"1/3", "0.333333333333"},
		{"1000000*1000000", "1.0E+12"},
		{"0.000001", "1.0E-6"},
		{"2 3 +", "5"},
		{"2(3)", "6"},
		{"3 <> 3", `run-time error: too few parameters for operator "<" (2 -> 1)`},
		{"2 < 3 < 4", "false"},
		{"!0", "1"},
		{"min(1,2)", "1"},
		{"1/0", "run-time error: division by zero"},
		{"(1", "parser error: incorrect nesting of `(` and `)`"},
		{"1)", "parser error: unexpected token `)`"},
		{"1,5", "parser error: missing token `(` or misplaced token `,`"},
		{"3 = 3", "syntax error near `= 3`"},
		{"1e3", `run-time error: undefined constant "e3"`},
		{"", ""},
	}
	for _, c := range cases {
		if got := evalExpr(c.in); got != c.want {
			t.Errorf("evalExpr(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func FuzzEvalExpr(f *testing.F) {
	for _, s := range []string{"1+2", "(((", "2^3^-1", "min(", ")))", "1,2,3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		evalExpr(s) // must not panic
	})
}
