package wikitm

import (
	"regexp"
	"strings"
)

var (
	doubleQuotes = regexp.MustCompile("``(.*?)''")
	lowQuotes    = regexp.MustCompile(",,(.*?)''")
	singleQuotes = regexp.MustCompile("`(.*?)'")
)

// curly quotes, « », dashes, ... and nbsp in numbers/units
func typographyRule(p *parser) {
	pair := func(re *regexp.Regexp, open, close string) {
		p.replace(re, func(m []string) string {
			return p.addToken(literal(open)) + m[1] + p.addToken(literal(close))
		})
	}
	pair(doubleQuotes, "&#8220;", "&#8221;")
	pair(lowQuotes, "&#8222;", "&#8221;")
	pair(singleQuotes, "&#8216;", "&#8217;")

	p.src = strings.ReplaceAll(p.src, "<<", p.addToken(literal("&#171;")))
	p.src = strings.ReplaceAll(p.src, ">>", p.addToken(literal("&#187;")))

	nbsp := p.addToken(literal("&#160;"))
	p.src = keepTogether(p.src, nbsp)

	ellipsis := p.addToken(literal("&#8230;"))
	p.src = strings.ReplaceAll(p.src, "...", ellipsis)
	p.src = strings.ReplaceAll(p.src, ". . .", ellipsis)
	p.src = strings.ReplaceAll(p.src, "--", p.addToken(literal("&#8212;")))
}

// "1 000 000" and "5 kg" shouldn't wrap
func keepTogether(s, nbsp string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' && i > 0 && isDigit(s[i-1]) && i+1 < len(s) &&
			(isDigit(s[i+1]) || startsWithUnit(s[i+1:])) {
			b.WriteString(nbsp)
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }
