package wikitm

import (
	"regexp"
	"strings"
)

// PHP \s without /u
const space = ` \t\n\v\f\r`

// markupPattern for **bold** and co. No whitespace right inside the marks,
// lazy. "****" matches too, Tidy drops the empty <strong>.
func markupPattern(mark string) *regexp.Regexp {
	m := regexp.QuoteMeta(mark)
	return regexp.MustCompile(m + `((?:[^` + space + `](?:.*?[^` + space + `])??)??)` + m)
}

// open token + group 1 + close token, the text stays for later rules
func wrapRule(re *regexp.Regexp, open, close string) rule {
	return func(p *parser) {
		p.replace(re, func(m []string) string {
			return p.addToken(literal(open)) + m[1] + p.addToken(literal(close))
		})
	}
}

var (
	strongRule    = wrapRule(markupPattern("**"), "<strong>", "</strong>")
	emphasisRule  = wrapRule(markupPattern("//"), "<em>", "</em>")
	underlineRule = wrapRule(markupPattern("__"), `<span style="text-decoration: underline;">`, "</span>")
	// needs text inside, "a----b" is a pair of dashes (typography)
	strikethroughRule = wrapRule(
		regexp.MustCompile(`--([^`+space+`](?:.*?[^`+space+`])??)--`),
		`<span style="text-decoration: line-through;">`, "</span>")
	superscriptRule = wrapRule(markupPattern("^^"), "<sup>", "</sup>")
	subscriptRule   = wrapRule(markupPattern(",,"), "<sub>", "</sub>")
	// extra braces go inside, "{{{a}}}" is <tt>{a}</tt>
	monoRule = wrapRule(regexp.MustCompile(`\{\{(\{*.*?\}*)\}\}`), "<tt>", "</tt>")
)

var (
	// "rgba(0, 0, 0, 0.5)" doesn't work, the dot isn't allowed
	colorPattern = regexp.MustCompile(`##([-a-zA-Z0-9#(), ]+)\|(.+?)##`)
	hexColor     = regexp.MustCompile(`^(?:[0-9a-f]{3}|[0-9a-f]{6})$`)
)

// ##color|text##. 3 or 6 hex digits get a "#" in front.
func colorRule(p *parser) {
	p.replace(colorPattern, func(m []string) string {
		color := strings.ToLower(strings.Trim(m[1], " "))
		if hexColor.MatchString(color) {
			color = "#" + color
		}
		open := p.addToken(literal(`<span style="color: ` + color + `">`))
		return open + m[2] + p.addToken(literal("</span>"))
	})
}

func (p *parser) replace(re *regexp.Regexp, fn func(m []string) string) {
	var b strings.Builder
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(p.src, -1) {
		b.WriteString(p.src[last:loc[0]])
		m := make([]string, len(loc)/2)
		for i := range m {
			if loc[2*i] >= 0 {
				m[i] = p.src[loc[2*i]:loc[2*i+1]]
			}
		}
		b.WriteString(fn(m))
		last = loc[1]
	}
	b.WriteString(p.src[last:])
	p.src = b.String()
}
