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

// footnoteBlockRule puts the footnote texts at the first [[footnoteblock]],
// or at the end. They go back into the source so they still get parsed.
// A second [[footnoteblock]] just stays text. title="" hides the title,
// hide="true" the whole block.
func footnoteBlockRule(p *parser) {
	loc := footnoteBlockTag.FindStringSubmatchIndex(p.src)
	// no tag. Go before the final newline (PHP's $) or we get a <br /> after
	start := len(p.src)
	if strings.HasSuffix(p.src, "\n") {
		start--
	}
	end, args := start, ""
	if loc != nil {
		start, end = loc[0], loc[1]
		if loc[2] >= 0 {
			args = p.src[loc[2]:loc[3]]
		}
	}
	block := ""
	opts := options(args)
	if len(p.footnotes) > 0 && !isOn(opts["hide"]) {
		title, hasTitle := opts["title"]
		if !hasTitle {
			title = p.msg("footnote-block-title")
		}
		open := `<div class="footnotes-footer">`
		if title != "" {
			open += `<div class="title">` + escaper.Replace(title) + `</div>`
		}
		var b strings.Builder
		b.WriteString("\n" + p.addToken(blockHTML(open)))
		for i, text := range p.footnotes {
			n := strconv.Itoa(i + 1)
			b.WriteString(p.addToken(blockHTML(`<div class="footnote-footer" id="footnote-` + n +
				`"><a href="javascript:;" onclick="` + jumpCall("footnoteref-"+n) + `"` + dataAttr("footnote-back") + `>` + n + "</a>. ")))
			b.WriteString(text + "\n\n")
			b.WriteString(p.addToken(blockHTML("</div>")))
		}
		b.WriteString(p.addToken(blockHTML("</div>")) + "\n")
		block = b.String()
	}
	p.src = p.src[:start] + block + p.src[end:]
}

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
