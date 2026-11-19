package wikitm

import (
	"regexp"
	"strings"
)

var spanPattern = &nestedPattern{
	head: regexp.MustCompile(`(?i)^\[\[span(_)?(\s[^\]]*)?\]\]`),
	end:  endTag("[[/span]]", ""),
}

// Body stays in the source, blank lines and all. [[span_]] trims newlines
// at the edges, and a line starting with it gets no <p> (same as [[a_]]).
func spanRule(p *parser) {
	p.replaceNested(spanPattern, func(m *nestedMatch) string {
		open := "<span" + attrString(parseAttrs("span", m.head[2])) + ">"
		if m.head[1] == "_" {
			return p.addToken(lineStartBlock(open)) + strings.Trim(m.body, "\n") + p.addToken(literal("</span>"))
		}
		return p.addToken(literal(open)) + m.body + p.addToken(literal("</span>"))
	})
}

var (
	sizePattern = &nestedPattern{
		head: regexp.MustCompile(`(?is)^\[\[size\s([^\]]+)\]\]`),
		end:  endTag("[[/size]]", ""),
	}
	// em/px/% or a keyword. no pt, "12pt" stays text
	fontSize = regexp.MustCompile(`^(?:[0-9.]{1,5}(?:em|px|%)|xx-small|x-small|small|medium|large|x-large|xx-large|smaller|larger)$`)
)

func sizeRule(p *parser) {
	p.replaceNested(sizePattern, func(m *nestedMatch) string {
		size := strings.TrimSpace(m.head[1])
		if !fontSize.MatchString(size) {
			// leave it (and everything inside), next pass skips it too
			return p.src[m.start:m.end]
		}
		open := `<span style="font-size:` + size + `;">`
		return p.addToken(literal(open)) + m.body + p.addToken(literal("</span>"))
	})
}
