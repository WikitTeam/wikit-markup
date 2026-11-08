package wikitm

import (
	"regexp"
	"strconv"
)

type tocEntry struct {
	level int
	id    string
	text  string // the heading's text as the source has it at that point
}

// takes the blank lines around it too
var tocTag = regexp.MustCompile(`(?m)^\n*\[\[(f[<>])?toc( [^\]]*)?\]\]\n*`)

// tocRule runs right after headings. Entries copy the heading text as it is
// at that point, so bold etc. get applied to both later.
//
// Plain [[toc]] sits in a borderless table so it's only as wide as the
// entries. f< / f> float instead.
func tocRule(p *parser) {
	p.replace(tocTag, func(m []string) string {
		float := m[1]
		open := ""
		if float == "" {
			open = `<table style="margin:0; padding:0"><tr><td style="margin:0; padding:0">`
		}
		open += `<div id="toc"`
		switch float {
		case "f<":
			open += ` class="floatleft"`
		case "f>":
			open += ` class="floatright"`
		}
		open += `><div id="toc-action-bar"><a href="javascript:;" onclick="WIKIDOT.page.listeners.foldToc(event)"` + dataAttr("toc-fold") + `>` +
			escaper.Replace(p.msg("toc-close")) +
			`</a><a style="display: none" href="javascript:;" onclick="WIKIDOT.page.listeners.unfoldToc(event)"` + dataAttr("toc-unfold") + `>` +
			escaper.Replace(p.msg("toc-open")) + `</a></div>` +
			`<div class="title">` + escaper.Replace(p.msg("table-of-contents")) + `</div><div id="toc-list">`
		out := p.addToken(blockHTML(open))
		for _, e := range p.tocEntries {
			// marked, flattenMarked turns the entry back into plain text
			out += p.addToken(blockHTML("\n" + `<div style="margin-left: ` + strconv.Itoa(e.level) + `em;"><a href="#` + e.id + `" ` + plainTextMark + `="">`))
			out += e.text
			out += p.addToken(blockHTML("</a></div>"))
		}
		close := "\n</div></div>"
		if float == "" {
			close += "</td></tr></table>"
		}
		out += p.addToken(blockHTML(close))
		return "\n\n" + out + "\n\n"
	})
}

// space after # is required
var anchorTag = regexp.MustCompile(`(?i)\[\[# ([-_A-Za-z0-9.%]+?)\]\]`)

func anchorRule(p *parser) {
	p.replace(anchorTag, func(m []string) string {
		return p.addToken(literal(`<a name="` + escaper.Replace(m[1]) + `"></a>`))
	})
}
