package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

// Eats the whitespace before it so the marker sticks to the word. No nesting.
var footnoteTag = regexp.MustCompile(`(?s)[ \t\n\v\f\r]*\[\[footnote\]\](.*?)\[\[/footnote\]\]`)

func footnoteRule(p *parser) {
	p.replace(footnoteTag, func(m []string) string {
		p.footnotes = append(p.footnotes, phpTrim(m[1]))
		n := strconv.Itoa(len(p.footnotes))
		return p.addToken(literal(`<sup class="footnoteref"><a id="footnoteref-` + n +
			`" href="javascript:;" class="footnoteref" onclick="` + jumpCall("footnote-"+n) + `"` + dataAttr("footnote-ref") + `>` + n + "</a></sup>"))
	})
}

var footnoteBlockTag = regexp.MustCompile(`\[\[footnoteblock(\s+[^\]]+)?\]\]`)

func isOn(v string) bool {
	switch strings.ToLower(v) {
	case "true", "t", "1", "yes":
		return true
	}
	return false
}

// Same onclick as Wikidot because themes select [onclick*="footnote-"].
// ids are [a-z0-9-] so no escaping.
func jumpCall(id string) string {
	return "WIKIDOT.page.utils.scrollToReference('" + id + "')"
}
