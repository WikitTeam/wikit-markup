package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// [[/math]] on its own line. Wikidot also handles a nested [[math]]
	// but no formula ever has one.
	mathBlock  = regexp.MustCompile(`(?ims)^\[\[math(\s+[a-z0-9_]*?)?((?:\s+[a-z0-9]+="[^"]*")*)\s*\]\](.*?)\n\[\[/math\]\](?:\s|$)`)
	inlineMath = regexp.MustCompile(`\[\[\$(.*?)\$\]\]`)
	erefTag    = regexp.MustCompile(`\[\[eref (.*?)\]\]`)
)

// mathRule numbers equations in order, the label is for [[eref]]. Same HTML
// shape as Wikidot but we do MathML on the server instead of MathJax.
// type="eqnarray" aligns on "&".
func mathRule(p *parser) {
	p.replace(mathBlock, func(m []string) string {
		p.equationCount++
		n := strconv.Itoa(p.equationCount)
		if p.equations == nil {
			p.equations = map[string]int{}
		}
		p.equations[phpTrim(m[1])] = p.equationCount
		tex := phpTrim(m[3])
		if options(m[2])["type"] == "eqnarray" {
			tex = `\begin{eqnarray}` + tex + `\end{eqnarray}`
		}
		return "\n\n" + p.addToken(blockHTML(`<span class="equation-number">(`+n+`)</span>`+"\n"+
			`<div class="math-equation" id="equation-`+n+`">`+p.deferHTML(texToMathML(tex, true))+"</div>")) + "\n\n"
	})
}

func inlineMathRule(p *parser) {
	p.replace(inlineMath, func(m []string) string {
		return p.addToken(literal(`<span class="math-inline">` +
			p.deferHTML(texToMathML(phpTrim(m[1]), false)) + "</span>"))
	})
}

// The equation can be anywhere on the page, before or after. Unknown label
// shows "??", Wikidot shows nothing there.
func erefRule(p *parser) {
	p.replace(erefTag, func(m []string) string {
		return p.addToken(equationLink(phpTrim(m[1])))
	})
}

type equationLink string

func (e equationLink) html(p *parser) string {
	// Wikidot still emits the onclick for a missing one, to "equation-"
	text, target := "??", ""
	if n, ok := p.equations[string(e)]; ok {
		text, target = strconv.Itoa(n), strconv.Itoa(n)
	}
	return `<a class="eref" href="javascript:;" onclick="` + scrollCall("equation-"+target) + `"` + hookAttr("equation-ref") + `>` + text + "</a>"
}

// formula source, Text() skips it
func mathText(tag string) bool { return strings.EqualFold(tag, "annotation") }
