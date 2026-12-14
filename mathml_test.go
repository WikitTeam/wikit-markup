package wikitm

import (
	"strings"
	"testing"
)

// inner MathML, no <math> wrapper
func TestTeXToMathML(t *testing.T) {
	tests := []struct{ tex, want string }{
		{"x", "<mi>x</mi>"},
		{"x+1", "<mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow>"},
		{"3.14", "<mn>3.14</mn>"},
		{"a-b", "<mrow><mi>a</mi><mo>−</mo><mi>b</mi></mrow>"},
		{"x^2", "<msup><mi>x</mi><mn>2</mn></msup>"},
		{"x_i^2", "<msubsup><mi>x</mi><mi>i</mi><mn>2</mn></msubsup>"},
		{"x^{a+b}", "<msup><mi>x</mi><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow></msup>"},
		{"f'", "<msup><mi>f</mi><mo>′</mo></msup>"},
		{"f''(x)", `<mrow><msup><mi>f</mi><mo>′′</mo></msup><mo stretchy="false">(</mo><mi>x</mi><mo stretchy="false">)</mo></mrow>`},
		{`\frac{a}{b}`, "<mfrac><mi>a</mi><mi>b</mi></mfrac>"},
		{`\frac12`, "<mfrac><mn>1</mn><mn>2</mn></mfrac>"},
		{`{a \over b}`, "<mfrac><mi>a</mi><mi>b</mi></mfrac>"},
		{`\sqrt{x}`, "<msqrt><mi>x</mi></msqrt>"},
		{`\sqrt[3]{x}`, "<mroot><mi>x</mi><mn>3</mn></mroot>"},
		{`\alpha\Omega`, `<mrow><mi>α</mi><mi mathvariant="normal">Ω</mi></mrow>`},
		{`a \leq b`, "<mrow><mi>a</mi><mo>≤</mo><mi>b</mi></mrow>"},
		{`\infty`, "<mi>∞</mi>"},
		{`\sin x`, "<mrow><mi>sin</mi><mo>&#x2061;</mo><mi>x</mi></mrow>"},
		{`\sin^2 x`, "<mrow><msup><mi>sin</mi><mn>2</mn></msup><mo>&#x2061;</mo><mi>x</mi></mrow>"},
		{`\mathbb{R}`, "<mi>ℝ</mi>"},
		{`\mathbf{v}`, "<mi>𝐯</mi>"},
		{`\mathrm{d}x`, `<mrow><mi mathvariant="normal">d</mi><mi>x</mi></mrow>`},
		{`\mathcal{L}`, "<mi>ℒ</mi>"},
		{`\text{if } x`, "<mrow><mtext>if </mtext><mi>x</mi></mrow>"},
		{`\hat{x}`, `<mover accent="true"><mi>x</mi><mo stretchy="false">^</mo></mover>`},
		{`\overline{AB}`, `<mover accent="true"><mrow><mi>A</mi><mi>B</mi></mrow><mo>‾</mo></mover>`},
		{`\left( \frac{a}{b} \right)`, `<mrow><mo fence="true" stretchy="true">(</mo><mfrac><mi>a</mi><mi>b</mi></mfrac><mo fence="true" stretchy="true">)</mo></mrow>`},
		{`\left. x \right|`, `<mrow><mi>x</mi><mo fence="true" stretchy="true">|</mo></mrow>`},
		{`\{x\}`, `<mrow><mo stretchy="false">{</mo><mi>x</mi><mo stretchy="false">}</mo></mrow>`},
		{`a\,b`, `<mrow><mi>a</mi><mspace width="0.167em"></mspace><mi>b</mi></mrow>`},
		{`\binom{n}{k}`, `<mrow><mo>(</mo><mfrac linethickness="0"><mi>n</mi><mi>k</mi></mfrac><mo>)</mo></mrow>`},
		{`a \not\in B`, "<mrow><mi>a</mi><mo>∉</mo><mi>B</mi></mrow>"},
		{`a \not= b`, "<mrow><mi>a</mi><mo>≠</mo><mi>b</mi></mrow>"},
		{`\begin{pmatrix} 1 & 0 \\ 0 & 1 \end{pmatrix}`, `<mrow><mo>(</mo><mtable columnalign="center"><mtr><mtd><mn>1</mn></mtd><mtd><mn>0</mn></mtd></mtr><mtr><mtd><mn>0</mn></mtd><mtd><mn>1</mn></mtd></mtr></mtable><mo>)</mo></mrow>`},
		{`\begin{cases} 1 & x>0 \\ 0 & \text{else} \end{cases}`, `<mrow><mo>{</mo><mtable columnalign="left left"><mtr><mtd><mn>1</mn></mtd><mtd><mrow><mi>x</mi><mo>&gt;</mo><mn>0</mn></mrow></mtd></mtr><mtr><mtd><mn>0</mn></mtd><mtd><mtext>else</mtext></mtd></mtr></mtable></mrow>`},
		{`\begin{align} a &= b \\ \end{align}`, `<mtable columnalign="right left"><mtr><mtd><mi>a</mi></mtd><mtd><mrow><mo>=</mo><mi>b</mi></mrow></mtd></mtr></mtable>`},
		{`\color{red}{x} y`, `<mstyle mathcolor="red"><mrow><mi>x</mi><mi>y</mi></mrow></mstyle>`},
		{`\textcolor{"><script>}{x}`, `<mstyle mathcolor="black"><mi>x</mi></mstyle>`},
		{`a < b & c`, "<mrow><mi>a</mi><mo>&lt;</mo><mi>b</mi><mi>c</mi></mrow>"},
		{`\foo x`, `<mrow><merror><mtext>\foo</mtext></merror><mi>x</mi></mrow>`},
		{`x % comment` + "\n" + `+ y`, "<mrow><mi>x</mi><mo>+</mo><mi>y</mi></mrow>"},
		{`}x{`, `<mrow><mo>}</mo><mi>x</mi></mrow>`},
		{``, "<mrow></mrow>"},
		{`^2`, "<msup><mrow></mrow><mn>2</mn></msup>"},
		{`x^`, "<msup><mi>x</mi><mrow></mrow></msup>"},
		{`\frac{a`, "<mfrac><mi>a</mi><mrow></mrow></mfrac>"},
	}
	for _, tt := range tests {
		got := texToMathML(tt.tex, false)
		got = strings.TrimPrefix(got, `<math xmlns="http://www.w3.org/1998/Math/MathML" display="inline"><semantics>`)
		got, _, _ = strings.Cut(got, "<annotation")
		if got != mrow(tt.want) {
			t.Errorf("%q\n got: %s\nwant: %s", tt.tex, got, mrow(tt.want))
		}
	}
}

func TestTeXLimits(t *testing.T) {
	block := texToMathML(`\sum_{i=1}^n i`, true)
	if !strings.Contains(block, "<munderover><mo movablelimits=\"false\">∑</mo>") {
		t.Errorf("display: %s", block)
	}
	inline := texToMathML(`\sum_{i=1}^n i`, false)
	if !strings.Contains(inline, "<msubsup><mo movablelimits=\"false\">∑</mo>") {
		t.Errorf("inline: %s", inline)
	}
	integral := texToMathML(`\int_0^1 f`, true)
	if !strings.Contains(integral, "<msubsup>") {
		t.Errorf("integral: %s", integral)
	}
}

// must not blow the stack
func TestTeXDepth(t *testing.T) {
	for _, deep := range []string{
		strings.Repeat("{", 10000) + "x" + strings.Repeat("}", 10000),
		strings.Repeat(`\hat`, 10000) + "x",
		strings.Repeat(`\sqrt[`, 10000) + "x",
		strings.Repeat(`\left(`, 10000) + "x",
		strings.Repeat(`a \over `, 10000) + "x",
		strings.Repeat(`\color{red} `, 10000) + "x",
		strings.Repeat(`\begin{matrix}`, 10000) + "x",
	} {
		if out := texToMathML(deep, false); !strings.Contains(out, "<merror>") && !strings.Contains(out, "<mfrac>") {
			t.Errorf("no error for deep nesting: %.200s", out)
		}
	}
}

func FuzzTeXToMathML(f *testing.F) {
	for _, s := range []string{`\frac{a}{b}`, `\left( x \right)`, `\begin{matrix} a & b \\ c \end{matrix}`,
		`x_i^2`, `\sqrt[3]{x}`, `\text{a{b}c}`, `\not\in`, `{a \over b}`, `\color{red} x`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		texToMathML(s, true)
	})
}

// Text() keeps the characters, drops the LaTeX
func TestMathText(t *testing.T) {
	if got := (Options{}).Text(`a [[$ x^2 $]] b`); got != "a x2 b" {
		t.Errorf("got %q", got)
	}
}
