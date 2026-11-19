package wikitm

import (
	"regexp"
	"slices"
	"strings"
)

var anchorBlockPattern = &nestedPattern{
	head: regexp.MustCompile(`(?i)^\[\[a(_)?(\s[^\]]*)?\]\]`),
	end:  endTag("[[/a]]", ""),
}

// anchorBlockRule is [[a href="..."]]...[[/a]]. A blank line inside splits
// it into paragraphs and Tidy repeats the <a> in each one.
//
// Unknown scheme = page name, "javascript:alert(1)" ends up as
// "javascript:alert-1". javascript:; is allowed.
func anchorBlockRule(p *parser) {
	p.replaceNested(anchorBlockPattern, func(m *nestedMatch) string {
		attrs := parseAttrs("a", m.head[2])
		href := ""
		for _, kv := range attrPairs(m.head[2]) {
			if kv[0] == "href" {
				href = unquote(kv[1])
			}
		}
		link, newTab := anchorHref(href)
		if newTab && !slices.ContainsFunc(attrs, func(a attr) bool { return a.key == "target" }) {
			attrs = append(attrs, attr{key: "target", val: "_blank"})
		}
		out := `<a href="` + escaper.Replace(link) + `"` + attrString(attrs)
		var open token = literal(out + ">")
		body := m.body
		if m.head[1] == "_" {
			// line starting with [[a_]] gets no <p>, Wikidot treats it
			// like a block here for some reason
			open = lineStartBlock(out + ">")
			body = strings.Trim(body, "\n")
		}
		return p.addToken(open) + body + p.addToken(literal("</a>"))
	})
}

// "*" = new tab, only for URLs and / or # links. "*javascript:;" turns into
// a page name.
func anchorHref(href string) (out string, newTab bool) {
	href = phpTrim(href)
	star := strings.HasPrefix(href, "*")
	href = strings.TrimPrefix(href, "*")
	newTab = star && (looksLikeURL(href) || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "/"))
	switch {
	case href == "javascript:;" && !star:
	case looksLikeURL(href), strings.HasPrefix(href, "#"):
	case strings.Contains(href, ":"):
		href = unixName(href)
	}
	return strings.ReplaceAll(href, " ", "%20"), newTab
}
