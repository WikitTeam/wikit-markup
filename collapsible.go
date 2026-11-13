package wikitm

import (
	"regexp"
	"strings"
)

// keeps case. Wikidot wants hideLocation, parseAttrs would lowercase it
var rawAttr = regexp.MustCompile(`([A-Za-z][A-Za-z0-9_-]*)="((?:[^"\\]|\\.)*)"`)

// block options like show="..."
func options(s string) map[string]string {
	opts := map[string]string{}
	for _, m := range rawAttr.FindAllStringSubmatch(s, -1) {
		if _, seen := opts[m[1]]; !seen {
			opts[m[1]] = unquote(m[2])
		}
	}
	return opts
}

var collapsiblePattern = &nestedPattern{
	head: regexp.MustCompile(`(?is)^(\n)?\[\[collapsible(\s[^\]]*)?\]\]`),
	end:  endTag("[[/collapsible]]", " "),
}

// collapsibleRule. folded="no" or "false" starts open, hideLocation is
// top/bottom/both. Spaces in the link text don't break.
//
// Can go anywhere, eats the spaces after [[/collapsible]]. Nesting and
// align= are extras, Wikidot has neither.
func collapsibleRule(p *parser) {
	p.replaceNested(collapsiblePattern, func(m *nestedMatch) string {
		opts := options(m.head[2])
		show := opts["show"]
		if show == "" {
			show = p.msg("collapsible-open")
		}
		hide := opts["hide"]
		if hide == "" {
			hide = p.msg("collapsible-hide")
		}
		align := ""
		switch a := opts["align"]; a {
		case "left", "right", "center", "justify":
			align = ` style="text-align: ` + a + `;"`
		}
		folded := opts["folded"] != "no" && opts["folded"] != "false"
		where := opts["hideLocation"]
		hideLink := `<div class="collapsible-block-unfolded-link"` + align + `>` + collapsibleLink(hide, "collapsible-fold") + `</div>`

		open := `<div class="collapsible-block"><div class="collapsible-block-folded"`
		if !folded {
			open += ` style="display:none"`
		}
		open += align + ">" + collapsibleLink(show, "collapsible-unfold") + `</div><div class="collapsible-block-unfolded"`
		if folded {
			open += ` style="display:none"`
		}
		open += ">"
		if where != "bottom" {
			open += hideLink
		}
		open += `<div class="collapsible-block-content">`
		close := "</div>"
		if where == "bottom" || where == "both" {
			close += hideLink
		}
		close += "</div></div>"
		return m.head[1] + m.head[1] + p.addToken(blockStart(open)) + "\n\n" + m.body + "\n\n" + p.addToken(blockEnd(close))
	})
}

func collapsibleLink(text, hook string) string {
	return `<a class="collapsible-block-link" href="javascript:;"` + dataAttr(hook) + `>` +
		strings.ReplaceAll(escaper.Replace(text), " ", "&nbsp;") + "</a>"
}
