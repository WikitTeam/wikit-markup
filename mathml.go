package wikitm

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// texToMathML handles the LaTeX that wiki pages actually use, not all of it.
// Unknown stuff renders as an error inside the formula. Source goes into an
// annotation so copy/paste still works.
//
// TODO unknown commands just error out, add the common ones as they show up
func texToMathML(tex string, display bool) string {
	p := &texParser{src: tex, toks: lexTeX(tex), display: display}
	body := p.row(p.list(nil))
	mode := "inline"
	if display {
		mode = "block"
	}
	return `<math xmlns="http://www.w3.org/1998/Math/MathML" display="` + mode + `"><semantics>` +
		mrow(body) + `<annotation encoding="application/x-tex">` + escaper.Replace(tex) +
		"</annotation></semantics></math>"
}

// command (\alpha, \{), number, letter, one of { } ^ _ & ~ ' , or any other
// char which we treat as an operator
type texToken struct {
	kind     byte   // 'c' command, 'n' number, 'l' letter, 'o' other, or the character itself
	text     string // the command name without "\", or the characters
	pos, end int    // where the token is in the source
}

func lexTeX(s string) []texToken {
	var toks []texToken
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		start := i
		switch {
		case r == '%':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		case unicode.IsSpace(r):
			i += size
			continue
		case r == '\\':
			j := i + 1
			switch {
			case j < len(s) && isASCIILetter(s[j]):
				for j < len(s) && isASCIILetter(s[j]) {
					j++
				}
			case j < len(s):
				_, n := utf8.DecodeRuneInString(s[j:])
				j += n
			}
			toks = append(toks, texToken{kind: 'c', text: s[i+1 : j], pos: start, end: j})
			i = j
			continue
		case r >= '0' && r <= '9', r == '.' && i+1 < len(s) && isDigit(s[i+1]):
			j := i
			for j < len(s) && isDigit(s[j]) {
				j++
			}
			if j+1 < len(s) && s[j] == '.' && isDigit(s[j+1]) {
				j++
				for j < len(s) && isDigit(s[j]) {
					j++
				}
			}
			if j == i { // ".5"
				j++
				for j < len(s) && isDigit(s[j]) {
					j++
				}
			}
			toks = append(toks, texToken{kind: 'n', text: s[i:j], pos: start, end: j})
			i = j
			continue
		case unicode.IsLetter(r):
			toks = append(toks, texToken{kind: 'l', text: s[i : i+size], pos: start, end: i + size})
		case strings.ContainsRune("{}^_&~'", r):
			toks = append(toks, texToken{kind: byte(r), text: s[i : i+size], pos: start, end: i + size})
		default:
			toks = append(toks, texToken{kind: 'o', text: s[i : i+size], pos: start, end: i + size})
		}
		i += size
	}
	return toks
}

func isASCIILetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// nesting deeper than this is an error
const maxTeXDepth = 100

type texParser struct {
	src     string
	toks    []texToken
	i       int
	depth   int
	display bool
	font    string // mathvariant for letters and digits: "", "normal", "bold", ...
}

// atom kinds, decide where scripts go
const (
	atomPlain     = iota
	atomLimits    // \sum, \lim: scripts above and below in display mode
	atomFunction  // \sin: a function name, followed by an invisible apply
	atomAlwaysLim // \overbrace: scripts always above and below
)

func (p *texParser) peek() (texToken, bool) {
	if p.i >= len(p.toks) {
		return texToken{}, false
	}
	return p.toks[p.i], true
}

func (p *texParser) isCommand(names ...string) bool {
	t, ok := p.peek()
	if !ok || t.kind != 'c' {
		return false
	}
	for _, n := range names {
		if t.text == n {
			return true
		}
	}
	return false
}

func (p *texParser) row(nodes []string) string {
	if len(nodes) == 1 {
		return nodes[0]
	}
	return mrow(strings.Join(nodes, ""))
}

func mrow(inner string) string {
	if strings.HasPrefix(inner, "<mrow>") && strings.HasSuffix(inner, "</mrow>") && strings.Count(inner, "<mrow>") == 1 {
		return inner
	}
	return "<mrow>" + inner + "</mrow>"
}

// list reads terms until stop(), a "}" or EOF. A stray "}" at the top
// level is printed as-is.
func (p *texParser) list(stop func(texToken) bool) []string {
	var nodes []string
	for {
		t, ok := p.peek()
		if !ok || stop != nil && stop(t) {
			return nodes
		}
		if t.kind == '}' {
			if p.depth > 0 {
				return nodes
			}
			p.i++
			nodes = append(nodes, "<mo>}</mo>")
			continue
		}
		if t.kind == 'c' && takesRest[t.text] {
			if p.depth >= maxTeXDepth {
				p.i++
				continue
			}
			// eat the rest of the list, one level deeper
			p.depth++
			defer func() { p.depth-- }()
			switch t.text {
			case "displaystyle", "textstyle", "scriptstyle":
				p.i++
				rest := p.row(p.list(stop))
				style := map[string]string{
					"displaystyle": `displaystyle="true"`,
					"textstyle":    `displaystyle="false"`,
					"scriptstyle":  `displaystyle="false" scriptlevel="1"`,
				}[t.text]
				return append(nodes, "<mstyle "+style+">"+rest+"</mstyle>")
			case "over", "choose", "atop":
				// {a \over b}, everything before vs after
				p.i++
				num, den := p.row(nodes), p.row(p.list(stop))
				switch t.text {
				case "choose":
					return []string{"<mrow><mo>(</mo><mfrac linethickness=\"0\">" + num + den + "</mfrac><mo>)</mo></mrow>"}
				case "atop":
					return []string{"<mfrac linethickness=\"0\">" + num + den + "</mfrac>"}
				}
				return []string{"<mfrac>" + num + den + "</mfrac>"}
			}
		}
		before := p.i
		if node := p.term(); node != "" && node != "<mrow></mrow>" {
			nodes = append(nodes, node)
		}
		if p.i == before {
			p.i++ // never stand still
		}
	}
}

var takesRest = map[string]bool{
	"displaystyle": true, "textstyle": true, "scriptstyle": true,
	"over": true, "choose": true, "atop": true,
}

// atom + scripts (x^2, x_i, x', \sum_{i=1}^n)
func (p *texParser) term() string {
	base, kind := p.atom()
	limits := kind == atomAlwaysLim || kind == atomLimits && p.display
	var sub, sup string
	hasSub, hasSup, primes := false, false, 0
	for {
		t, ok := p.peek()
		if !ok {
			break
		}
		if t.kind == 'c' && (t.text == "limits" || t.text == "nolimits") {
			limits = t.text == "limits"
			p.i++
			continue
		}
		if t.kind == '\'' {
			primes++
			p.i++
			continue
		}
		if t.kind == '^' && !hasSup {
			p.i++
			sup, hasSup = p.arg(), true
			continue
		}
		if t.kind == '_' && !hasSub {
			p.i++
			sub, hasSub = p.arg(), true
			continue
		}
		break
	}
	if primes > 0 {
		prime := "<mo>" + strings.Repeat("′", primes) + "</mo>"
		if hasSup {
			sup = mrow(prime + sup)
		} else {
			sup = prime
		}
		hasSup = true
	}
	if !hasSub && !hasSup {
		if kind == atomFunction {
			return base + "<mo>&#x2061;</mo>"
		}
		return base
	}
	if base == "" {
		base = "<mrow></mrow>"
	}
	var out string
	switch {
	case hasSub && hasSup && limits:
		out = "<munderover>" + base + sub + sup + "</munderover>"
	case hasSub && hasSup:
		out = "<msubsup>" + base + sub + sup + "</msubsup>"
	case hasSub && limits:
		out = "<munder>" + base + sub + "</munder>"
	case hasSub:
		out = "<msub>" + base + sub + "</msub>"
	case limits:
		out = "<mover>" + base + sup + "</mover>"
	default:
		out = "<msup>" + base + sup + "</msup>"
	}
	if kind == atomFunction {
		out += "<mo>&#x2061;</mo>"
	}
	return out
}

func (p *texParser) arg() string {
	t, ok := p.peek()
	if !ok || t.kind == '}' {
		return "<mrow></mrow>"
	}
	if t.kind == '{' {
		return p.group()
	}
	if t.kind == 'n' && len(t.text) > 1 {
		// One digit per argument, \frac12 is 1/2
		p.toks[p.i].text, p.toks[p.i].pos = t.text[1:], t.pos+1
		return "<mn>" + p.styled(t.text[:1]) + "</mn>"
	}
	before := p.i
	node, _ := p.atom()
	if p.i == before {
		p.i++
	}
	if node == "" {
		return "<mrow></mrow>"
	}
	return node
}

func (p *texParser) group() string {
	p.i++ // "{"
	if p.depth >= maxTeXDepth {
		start := p.i
		p.skipGroupRest()
		return "<merror><mtext>" + escaper.Replace(p.text(start, p.i)) + "</mtext></merror>"
	}
	p.depth++
	nodes := p.list(func(t texToken) bool { return t.kind == '}' })
	p.depth--
	if t, ok := p.peek(); ok && t.kind == '}' {
		p.i++
	}
	return p.row(nodes)
}

func (p *texParser) skipGroupRest() {
	level := 1
	for ; p.i < len(p.toks); p.i++ {
		switch p.toks[p.i].kind {
		case '{':
			level++
		case '}':
			level--
			if level == 0 {
				p.i++
				return
			}
		}
	}
}

func (p *texParser) text(from, to int) string {
	if from >= to || from >= len(p.toks) {
		return ""
	}
	return p.src[p.toks[from].pos:p.toks[min(to, len(p.toks))-1].end]
}

// rawArg returns a {...} argument's source verbatim, including spaces.
func (p *texParser) rawArg() string {
	t, ok := p.peek()
	if !ok {
		return ""
	}
	if t.kind != '{' {
		p.i++
		return t.text
	}
	open := p.i
	p.i++
	p.skipGroupRest()
	closeTok := p.i - 1
	if closeTok <= open || p.toks[closeTok].kind != '}' {
		return p.src[t.end:]
	}
	return p.src[t.end:p.toks[closeTok].pos]
}

func (p *texParser) optArg() (string, bool) {
	t, ok := p.peek()
	if !ok || t.kind != 'o' || t.text != "[" {
		return "", false
	}
	p.i++
	p.depth++
	nodes := p.list(func(t texToken) bool { return t.kind == 'o' && t.text == "]" || t.kind == '}' })
	p.depth--
	if t, ok := p.peek(); ok && t.kind == 'o' && t.text == "]" {
		p.i++
	}
	return p.row(nodes), true
}

func (p *texParser) atom() (string, int) {
	t, ok := p.peek()
	if !ok {
		return "", atomPlain
	}
	switch t.kind {
	case '{':
		return p.group(), atomPlain
	case 'n':
		p.i++
		return "<mn>" + p.styled(t.text) + "</mn>", atomPlain
	case 'l':
		p.i++
		return p.letter(t.text), atomPlain
	case '~':
		p.i++
		return "<mtext>&#160;</mtext>", atomPlain
	case '&':
		p.i++ // outside a table it means nothing
		return "", atomPlain
	case '^', '_', '\'', '}':
		return "", atomPlain
	case 'c':
		p.i++
		// \hat\hat\hat x counts as nesting too
		if p.depth >= maxTeXDepth {
			return "<merror><mtext>\\" + escaper.Replace(t.text) + "</mtext></merror>", atomPlain
		}
		p.depth++
		defer func() { p.depth-- }()
		return p.command(t.text)
	}
	p.i++
	return operator(t.text), atomPlain
}

func (p *texParser) letter(s string) string {
	switch p.font {
	case "":
		return "<mi>" + escaper.Replace(s) + "</mi>"
	case "normal":
		return `<mi mathvariant="normal">` + escaper.Replace(s) + "</mi>"
	}
	return "<mi>" + p.styled(s) + "</mi>"
}

func (p *texParser) styled(s string) string {
	if p.font == "" || p.font == "normal" {
		return escaper.Replace(s)
	}
	var b strings.Builder
	for _, r := range s {
		b.WriteString(escaper.Replace(mathAlpha(r, p.font)))
	}
	return b.String()
}

// Brackets don't stretch here, \left/\right handle that.
func operator(s string) string {
	switch s {
	case "-":
		s = "−"
	case "*":
		s = "∗"
	}
	if strings.Contains("()[]|", s) && len(s) == 1 {
		return `<mo stretchy="false">` + s + "</mo>"
	}
	return "<mo>" + escaper.Replace(s) + "</mo>"
}

func (p *texParser) command(name string) (string, int) {
	if s, ok := texGreek[name]; ok {
		if unicode.IsUpper([]rune(s)[0]) {
			return `<mi mathvariant="normal">` + s + "</mi>", atomPlain
		}
		return "<mi>" + s + "</mi>", atomPlain
	}
	if s, ok := texSymbols[name]; ok {
		return "<mo>" + escaper.Replace(s) + "</mo>", atomPlain
	}
	if s, ok := texIdentifiers[name]; ok {
		return "<mi>" + s + "</mi>", atomPlain
	}
	if s, ok := texDelimiters[name]; ok {
		return `<mo stretchy="false">` + escaper.Replace(s) + "</mo>", atomPlain
	}
	if s, ok := texBigOps[name]; ok {
		kind := atomLimits
		if strings.Contains(s, "∫") || strings.Contains(s, "∮") {
			kind = atomPlain
		}
		return `<mo movablelimits="false">` + s + "</mo>", kind
	}
	if texLimitFunctions[name] {
		return "<mi>" + texFunctionName(name) + "</mi>", atomLimits
	}
	if texFunctions[name] {
		return "<mi>" + name + "</mi>", atomFunction
	}
	if w, ok := texSpaces[name]; ok {
		return `<mspace width="` + w + `"></mspace>`, atomPlain
	}
	if f, ok := texFonts[name]; ok {
		saved := p.font
		p.font = f
		node := p.arg()
		p.font = saved
		return node, atomPlain
	}
	if v, ok := texTextFonts[name]; ok {
		text := strings.NewReplacer("{", "", "}", "", `\ `, " ", `\{`, "{", `\}`, "}").Replace(p.rawArg())
		attr := ""
		if v != "" {
			attr = ` mathvariant="` + v + `"`
		}
		return "<mtext" + attr + ">" + escaper.Replace(text) + "</mtext>", atomPlain
	}
	if a, ok := texAccents[name]; ok {
		body := p.arg()
		if a.under {
			return "<munder accentunder=\"true\">" + body + "<mo>" + a.mark + "</mo></munder>", atomPlain
		}
		stretch := ""
		if !a.wide {
			stretch = ` stretchy="false"`
		}
		return "<mover accent=\"true\">" + body + "<mo" + stretch + ">" + a.mark + "</mo></mover>", atomPlain
	}
	switch name {
	case "frac", "dfrac", "tfrac", "cfrac":
		num := p.arg()
		den := p.arg()
		frac := "<mfrac>" + num + den + "</mfrac>"
		switch name {
		case "dfrac", "cfrac":
			frac = `<mstyle displaystyle="true">` + frac + "</mstyle>"
		case "tfrac":
			frac = `<mstyle displaystyle="false">` + frac + "</mstyle>"
		}
		return frac, atomPlain
	case "binom", "dbinom", "tbinom":
		top := p.arg()
		bottom := p.arg()
		return `<mrow><mo>(</mo><mfrac linethickness="0">` + top + bottom + "</mfrac><mo>)</mo></mrow>", atomPlain
	case "sqrt":
		if index, ok := p.optArg(); ok {
			return "<mroot>" + p.arg() + index + "</mroot>", atomPlain
		}
		return "<msqrt>" + p.arg() + "</msqrt>", atomPlain
	case "left":
		return p.fenced(), atomPlain
	case "right", "middle":
		// \right without \left, show the delimiter as is
		return p.delimiter(`stretchy="true"`), atomPlain
	case "big", "Big", "bigg", "Bigg", "bigl", "Bigl", "biggl", "Biggl",
		"bigr", "Bigr", "biggr", "Biggr", "bigm", "Bigm", "biggm", "Biggm":
		size := map[byte]string{'b': "1.2em", 'B': "1.623em"}[name[0]]
		if strings.HasPrefix(name, "bigg") {
			size = "2.047em"
		} else if strings.HasPrefix(name, "Bigg") {
			size = "2.470em"
		}
		return p.delimiter(`minsize="` + size + `" maxsize="` + size + `"`), atomPlain
	case "begin":
		return p.environment(strings.TrimSpace(p.rawArg())), atomPlain
	case "end":
		p.rawArg()
		return "", atomPlain
	case "overbrace", "underbrace":
		body := p.arg()
		if name == "overbrace" {
			return "<mover>" + body + "<mo>⏞</mo></mover>", atomAlwaysLim
		}
		return "<munder>" + body + "<mo>⏟</mo></munder>", atomAlwaysLim
	case "overset", "stackrel":
		over := p.arg()
		return "<mover>" + p.arg() + over + "</mover>", atomPlain
	case "underset":
		under := p.arg()
		return "<munder>" + p.arg() + under + "</munder>", atomPlain
	case "color", "textcolor":
		color := texColor(p.rawArg())
		if name == "color" {
			// \color = rest of the group
			rest := p.row(p.list(func(t texToken) bool { return t.kind == '}' }))
			return `<mstyle mathcolor="` + color + `">` + rest + "</mstyle>", atomPlain
		}
		return `<mstyle mathcolor="` + color + `">` + p.arg() + "</mstyle>", atomPlain
	case "boxed", "fbox":
		return `<menclose notation="box">` + p.arg() + "</menclose>", atomPlain
	case "cancel", "bcancel", "xcancel":
		notation := map[string]string{"cancel": "updiagonalstrike", "bcancel": "downdiagonalstrike",
			"xcancel": "updiagonalstrike downdiagonalstrike"}[name]
		return `<menclose notation="` + notation + `">` + p.arg() + "</menclose>", atomPlain
	case "phantom":
		return "<mphantom>" + p.arg() + "</mphantom>", atomPlain
	case "operatorname":
		name := strings.TrimSpace(p.rawArg())
		return "<mi>" + escaper.Replace(name) + "</mi>", atomFunction
	case "pmod":
		return `<mrow><mspace width="1em"></mspace><mo stretchy="false">(</mo><mi>mod</mi><mspace width="0.333em"></mspace>` +
			p.arg() + `<mo stretchy="false">)</mo></mrow>`, atomPlain
	case "bmod", "mod":
		return `<mo lspace="0.222em" rspace="0.222em">mod</mo>`, atomPlain
	case "not":
		// \not= is ≠, otherwise slash over the next operator
		if t, ok := p.peek(); ok && t.kind == 'o' && t.text == "=" {
			p.i++
			return "<mo>≠</mo>", atomPlain
		}
		node, _ := p.atom()
		if strings.HasPrefix(node, "<mo>") && strings.HasSuffix(node, "</mo>") {
			return strings.TrimSuffix(node, "</mo>") + "̸</mo>", atomPlain
		}
		return node, atomPlain
	case "label", "tag", "ref", "eqref":
		p.rawArg()
		return "", atomPlain
	case "nonumber", "notag", "limits", "nolimits", "\\", "cr", "newline", "hline", "allowbreak", "relax", "displaystyle":
		return "", atomPlain
	}
	return `<merror><mtext>\` + escaper.Replace(name) + "</mtext></merror>", atomPlain
}

func (p *texParser) delimiter(attrs string) string {
	d := p.delimiterChar()
	if d == "" {
		return ""
	}
	return `<mo fence="true" ` + attrs + ">" + escaper.Replace(d) + "</mo>"
}

// "." means no delimiter
func (p *texParser) delimiterChar() string {
	t, ok := p.peek()
	if !ok {
		return ""
	}
	p.i++
	switch t.kind {
	case 'o':
		if t.text == "." {
			return ""
		}
		return t.text
	case 'c':
		if s, ok := texDelimiters[t.text]; ok {
			return s
		}
		if s, ok := texSymbols[t.text]; ok {
			return s
		}
	case 'n':
		if t.text == "." {
			return ""
		}
	}
	p.i--
	return ""
}

func (p *texParser) fenced() string {
	open := p.delimiter(`stretchy="true"`)
	if p.depth >= maxTeXDepth {
		return open
	}
	p.depth++
	nodes := p.list(func(t texToken) bool { return t.kind == 'c' && t.text == "right" })
	p.depth--
	closing := ""
	if p.isCommand("right") {
		p.i++
		closing = p.delimiter(`stretchy="true"`)
	}
	return mrow(open + strings.Join(nodes, "") + closing)
}

func (p *texParser) environment(name string) string {
	switch strings.TrimSuffix(name, "*") {
	case "equation", "multline", "displaymath", "math":
		p.depth++
		nodes := p.list(func(t texToken) bool { return t.kind == 'c' && t.text == "end" })
		p.depth--
		if p.isCommand("end") {
			p.i++
			p.rawArg()
		}
		return p.row(nodes)
	}
	align := "center"
	switch strings.TrimSuffix(name, "*") {
	case "align", "aligned", "split", "alignat", "alignedat", "flalign":
		align = "right left"
	case "eqnarray":
		align = "right center left"
	case "cases", "dcases":
		align = "left left"
	case "array", "subarray":
		var cols []string
		for _, c := range p.rawArg() {
			switch c {
			case 'l':
				cols = append(cols, "left")
			case 'r':
				cols = append(cols, "right")
			case 'c':
				cols = append(cols, "center")
			}
		}
		if len(cols) > 0 {
			align = strings.Join(cols, " ")
		}
	}
	table := p.table(align)
	switch strings.TrimSuffix(name, "*") {
	case "pmatrix":
		return `<mrow><mo>(</mo>` + table + `<mo>)</mo></mrow>`
	case "bmatrix":
		return `<mrow><mo>[</mo>` + table + `<mo>]</mo></mrow>`
	case "Bmatrix":
		return `<mrow><mo>{</mo>` + table + `<mo>}</mo></mrow>`
	case "vmatrix":
		return `<mrow><mo>|</mo>` + table + `<mo>|</mo></mrow>`
	case "Vmatrix":
		return `<mrow><mo>‖</mo>` + table + `<mo>‖</mo></mrow>`
	case "cases", "dcases":
		return `<mrow><mo>{</mo>` + table + `</mrow>`
	}
	return table
}

func (p *texParser) table(align string) string {
	if p.depth >= maxTeXDepth {
		return "<mrow></mrow>"
	}
	p.depth++
	defer func() { p.depth-- }()
	stop := func(t texToken) bool {
		return t.kind == '&' || t.kind == 'c' && (t.text == "\\" || t.text == "cr" || t.text == "end")
	}
	var rows [][]string
	cells := []string{}
	for {
		cells = append(cells, p.row(p.list(stop)))
		t, ok := p.peek()
		if !ok || t.kind == '}' {
			rows = append(rows, cells)
			break
		}
		p.i++
		if t.kind == '&' {
			continue
		}
		if t.text == "end" {
			p.rawArg()
			rows = append(rows, cells)
			break
		}
		p.optArg() // \\[2pt]
		rows = append(rows, cells)
		cells = []string{}
	}
	// trailing \\ leaves an empty row, drop it
	if last := rows[len(rows)-1]; len(rows) > 1 && len(last) == 1 && last[0] == "<mrow></mrow>" {
		rows = rows[:len(rows)-1]
	}
	var b strings.Builder
	b.WriteString(`<mtable columnalign="` + align + `">`)
	for _, r := range rows {
		b.WriteString("<mtr>")
		for _, c := range r {
			b.WriteString("<mtd>" + c + "</mtd>")
		}
		b.WriteString("</mtr>")
	}
	b.WriteString("</mtable>")
	return b.String()
}

// color name or hex only, this goes into an attribute
func texColor(s string) string {
	s = strings.TrimSpace(s)
	for _, r := range s {
		if !(r == '#' || r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r))) {
			return "black"
		}
	}
	if s == "" {
		return "black"
	}
	return s
}

func texFunctionName(name string) string {
	switch name {
	case "limsup":
		return "lim sup"
	case "liminf":
		return "lim inf"
	}
	return name
}

func mathAlpha(r rune, font string) string {
	type start struct{ upper, lower, digit rune }
	starts := map[string]start{
		"bold":          {0x1D400, 0x1D41A, 0x1D7CE},
		"italic":        {0x1D434, 0x1D44E, 0},
		"bold-italic":   {0x1D468, 0x1D482, 0x1D7CE},
		"script":        {0x1D49C, 0x1D4B6, 0},
		"fraktur":       {0x1D504, 0x1D51E, 0},
		"double-struck": {0x1D538, 0x1D552, 0x1D7D8},
		"sans-serif":    {0x1D5A0, 0x1D5BA, 0x1D7E2},
		"monospace":     {0x1D670, 0x1D68A, 0x1D7F6},
	}
	// Unicode had these before the math alphanumerics block, the block has
	// holes where they would be
	holes := map[string]map[rune]rune{
		"italic":        {'h': 0x210E},
		"script":        {'B': 0x212C, 'E': 0x2130, 'F': 0x2131, 'H': 0x210B, 'I': 0x2110, 'L': 0x2112, 'M': 0x2133, 'R': 0x211B, 'e': 0x212F, 'g': 0x210A, 'o': 0x2134},
		"fraktur":       {'C': 0x212D, 'H': 0x210C, 'I': 0x2111, 'R': 0x211C, 'Z': 0x2128},
		"double-struck": {'C': 0x2102, 'H': 0x210D, 'N': 0x2115, 'P': 0x2119, 'Q': 0x211A, 'R': 0x211D, 'Z': 0x2124},
	}
	st, ok := starts[font]
	if !ok {
		return string(r)
	}
	if h, ok := holes[font][r]; ok {
		return string(h)
	}
	switch {
	case 'A' <= r && r <= 'Z':
		return string(st.upper + r - 'A')
	case 'a' <= r && r <= 'z':
		return string(st.lower + r - 'a')
	case '0' <= r && r <= '9' && st.digit != 0:
		return string(st.digit + r - '0')
	}
	return string(r)
}

var texGreek = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ", "varepsilon": "ε",
	"zeta": "ζ", "eta": "η", "theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ",
	"varkappa": "ϰ", "lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "omicron": "ο", "pi": "π",
	"varpi": "ϖ", "rho": "ρ", "varrho": "ϱ", "sigma": "σ", "varsigma": "ς", "tau": "τ",
	"upsilon": "υ", "phi": "ϕ", "varphi": "φ", "chi": "χ", "psi": "ψ", "omega": "ω",
	"digamma": "ϝ",
	"Gamma":   "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π",
	"Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	"varGamma": "Γ", "varDelta": "Δ", "varTheta": "Θ", "varLambda": "Λ", "varXi": "Ξ",
	"varPi": "Π", "varSigma": "Σ", "varUpsilon": "Υ", "varPhi": "Φ", "varPsi": "Ψ", "varOmega": "Ω",
}

// <mi>
var texIdentifiers = map[string]string{
	"infty": "∞", "partial": "∂", "nabla": "∇", "emptyset": "∅", "varnothing": "∅",
	"hbar": "ℏ", "hslash": "ℏ", "ell": "ℓ", "aleph": "ℵ", "beth": "ℶ", "gimel": "ℷ",
	"Re": "ℜ", "Im": "ℑ", "wp": "℘", "imath": "ı", "jmath": "ȷ", "complement": "∁",
	"angle": "∠", "measuredangle": "∡", "triangle": "△", "square": "□", "Box": "□",
	"blacksquare": "■", "diamond": "⋄", "Diamond": "◊", "lozenge": "◊", "clubsuit": "♣",
	"diamondsuit": "♢", "heartsuit": "♡", "spadesuit": "♠", "flat": "♭", "natural": "♮",
	"sharp": "♯", "top": "⊤", "bot": "⊥", "checkmark": "✓", "dagger": "†", "ddagger": "‡",
	"S": "§", "P": "¶", "copyright": "©", "pounds": "£", "degree": "°", "mho": "℧",
	"eth": "ð", "prime": "′", "backprime": "‵",
	"dots": "…", "ldots": "…", "cdots": "⋯", "vdots": "⋮", "ddots": "⋱", "dotsc": "…",
	"dotsb": "⋯", "dotsm": "⋯", "dotsi": "⋯", "dotso": "…",
}

// <mo>
var texSymbols = map[string]string{
	// binary operators
	"pm": "±", "mp": "∓", "times": "×", "div": "÷", "cdot": "⋅", "ast": "∗", "star": "⋆",
	"circ": "∘", "bullet": "∙", "oplus": "⊕", "ominus": "⊖", "otimes": "⊗", "oslash": "⊘",
	"odot": "⊙", "cap": "∩", "cup": "∪", "uplus": "⊎", "sqcap": "⊓", "sqcup": "⊔",
	"vee": "∨", "lor": "∨", "wedge": "∧", "land": "∧", "setminus": "∖", "smallsetminus": "∖",
	"wr": "≀", "amalg": "⨿", "bigtriangleup": "△", "bigtriangledown": "▽",
	"triangleleft": "◃", "triangleright": "▹", "lhd": "⊲", "rhd": "⊳", "unlhd": "⊴",
	"unrhd": "⊵", "dotplus": "∔", "ltimes": "⋉", "rtimes": "⋊", "centerdot": "⋅",
	"neg": "¬", "lnot": "¬", "colon": ":", "cdotp": "⋅", "ldotp": ".",
	// relations
	"leq": "≤", "le": "≤", "geq": "≥", "ge": "≥", "neq": "≠", "ne": "≠", "equiv": "≡",
	"approx": "≈", "approxeq": "≊", "sim": "∼", "simeq": "≃", "cong": "≅", "propto": "∝",
	"ll": "≪", "gg": "≫", "lll": "⋘", "ggg": "⋙", "leqslant": "⩽", "geqslant": "⩾",
	"prec": "≺", "succ": "≻", "preceq": "⪯", "succeq": "⪰", "subset": "⊂", "supset": "⊃",
	"subseteq": "⊆", "supseteq": "⊇", "subsetneq": "⊊", "supsetneq": "⊋", "sqsubset": "⊏",
	"sqsupset": "⊐", "sqsubseteq": "⊑", "sqsupseteq": "⊒", "in": "∈", "ni": "∋",
	"owns": "∋", "notin": "∉", "mid": "∣", "nmid": "∤", "parallel": "∥", "nparallel": "∦",
	"perp": "⊥", "vdash": "⊢", "dashv": "⊣", "models": "⊨", "vDash": "⊨", "Vdash": "⊩",
	"asymp": "≍", "doteq": "≐", "bowtie": "⋈", "smile": "⌣", "frown": "⌢",
	"lesssim": "≲", "gtrsim": "≳", "nless": "≮", "ngtr": "≯", "nleq": "≰", "ngeq": "≱",
	"nsim": "≁", "ncong": "≇", "nsubseteq": "⊈", "nsupseteq": "⊉", "therefore": "∴",
	"because": "∵", "forall": "∀", "exists": "∃", "nexists": "∄", "coloneqq": "≔",
	"triangleq": "≜",
	// arrows
	"to": "→", "rightarrow": "→", "leftarrow": "←", "gets": "←", "leftrightarrow": "↔",
	"Rightarrow": "⇒", "Leftarrow": "⇐", "Leftrightarrow": "⇔", "implies": "⟹",
	"impliedby": "⟸", "iff": "⟺", "longrightarrow": "⟶", "longleftarrow": "⟵",
	"longleftrightarrow": "⟷", "Longrightarrow": "⟹", "Longleftarrow": "⟸",
	"Longleftrightarrow": "⟺", "mapsto": "↦", "longmapsto": "⟼", "uparrow": "↑",
	"downarrow": "↓", "updownarrow": "↕", "Uparrow": "⇑", "Downarrow": "⇓",
	"Updownarrow": "⇕", "nearrow": "↗", "searrow": "↘", "swarrow": "↙", "nwarrow": "↖",
	"hookrightarrow": "↪", "hookleftarrow": "↩", "rightharpoonup": "⇀",
	"rightharpoondown": "⇁", "leftharpoonup": "↼", "leftharpoondown": "↽",
	"rightleftharpoons": "⇌", "leftrightarrows": "⇆", "rightrightarrows": "⇉",
	"twoheadrightarrow": "↠", "rightsquigarrow": "⇝", "leadsto": "⇝", "circlearrowleft": "↺",
	"circlearrowright": "↻", "curvearrowleft": "↶", "curvearrowright": "↷",
	// \# \$ etc.
	"#": "#", "$": "$", "%": "%", "&": "&", "_": "_", "/": "/",
}

// for \left / \right
var texDelimiters = map[string]string{
	"{": "{", "}": "}", "lbrace": "{", "rbrace": "}", "langle": "⟨", "rangle": "⟩",
	"lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈", "rceil": "⌉", "|": "‖", "Vert": "‖",
	"vert": "|", "lvert": "|", "rvert": "|", "lVert": "‖", "rVert": "‖", "lbrack": "[",
	"rbrack": "]", "backslash": "∖", "ulcorner": "⌜", "urcorner": "⌝", "llcorner": "⌞",
	"lrcorner": "⌟", "lgroup": "⟮", "rgroup": "⟯", "lmoustache": "⎰", "rmoustache": "⎱",
}

// In display mode integrals keep scripts on the side, the rest go above
// and below.
var texBigOps = map[string]string{
	"sum": "∑", "prod": "∏", "coprod": "∐", "int": "∫", "iint": "∬", "iiint": "∭",
	"oint": "∮", "bigcup": "⋃", "bigcap": "⋂", "bigsqcup": "⨆", "bigvee": "⋁",
	"bigwedge": "⋀", "bigoplus": "⨁", "bigotimes": "⨂", "bigodot": "⨀", "biguplus": "⨄",
}

var texLimitFunctions = map[string]bool{
	"lim": true, "limsup": true, "liminf": true, "max": true, "min": true, "sup": true,
	"inf": true, "det": true, "gcd": true, "Pr": true, "argmax": true, "argmin": true,
}

var texFunctions = map[string]bool{
	"sin": true, "cos": true, "tan": true, "cot": true, "sec": true, "csc": true,
	"arcsin": true, "arccos": true, "arctan": true, "sinh": true, "cosh": true, "tanh": true,
	"coth": true, "log": true, "ln": true, "lg": true, "exp": true, "deg": true, "dim": true,
	"hom": true, "ker": true, "arg": true,
}

var texSpaces = map[string]string{
	",": "0.167em", "thinspace": "0.167em", ":": "0.222em", ">": "0.222em",
	"medspace": "0.222em", ";": "0.278em", "thickspace": "0.278em", "!": "-0.167em",
	"negthinspace": "-0.167em", "quad": "1em", "qquad": "2em", " ": "0.333em",
	"enspace": "0.5em",
}

// \mathbf etc.
var texFonts = map[string]string{
	"mathrm": "normal", "mathup": "normal", "mathit": "", "mathnormal": "",
	"mathbf": "bold", "boldsymbol": "bold-italic", "bm": "bold-italic",
	"mathsf": "sans-serif", "mathtt": "monospace", "mathbb": "double-struck",
	"Bbb": "double-struck", "mathcal": "script", "mathscr": "script", "mathfrak": "fraktur",
}

// argument is text, not math
var texTextFonts = map[string]string{
	"text": "", "textrm": "", "textnormal": "", "mbox": "", "hbox": "", "textup": "",
	"textbf": "bold", "textit": "italic", "textsf": "sans-serif", "texttt": "monospace",
}

type texAccent struct {
	mark  string
	wide  bool // stretches over the whole argument
	under bool
}

var texAccents = map[string]texAccent{
	"hat": {mark: "^"}, "widehat": {mark: "^", wide: true}, "check": {mark: "ˇ"},
	"tilde": {mark: "~"}, "widetilde": {mark: "~", wide: true}, "acute": {mark: "´"},
	"grave": {mark: "`"}, "dot": {mark: "˙"}, "ddot": {mark: "¨"}, "breve": {mark: "˘"},
	"bar": {mark: "¯"}, "vec": {mark: "→"}, "mathring": {mark: "˚"},
	"overline": {mark: "‾", wide: true}, "overrightarrow": {mark: "→", wide: true},
	"overleftarrow": {mark: "←", wide: true}, "underline": {mark: "_", under: true},
}
