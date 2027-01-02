package wikitm

import (
	"html"
	"regexp"
	"strings"
)

// @@...@@ and @<...>@. Wikidot wraps them in a whitespace-preserving span.
//
// Spaces come out as &#32; there, Tidy doesn't see that as whitespace so
// "@@   @@" keeps all three. We use spaceMark and swap it back after Tidy.
type rawText string

func (r rawText) html(*parser) string {
	text := strings.ReplaceAll(escaper.Replace(string(r)), " ", string(spaceMark))
	return `<span style="white-space: pre-wrap;">` + text + "</span>"
}

// private use char, same idea as tokenMark / deferMark
const spaceMark = ''

func fillSpaces(s string) string {
	return strings.ReplaceAll(s, string(spaceMark), "&#32;")
}

// old raw syntax with two backquotes each side, no span
type plainText string

func (t plainText) html(*parser) string { return escaper.Replace(string(t)) }

var (
	// runs before @@, "@@<b>@@" is @<b>@ with @ on each side
	rawEntities  = regexp.MustCompile(`@<(.*?)>@`)
	raw          = regexp.MustCompile(`@@(.*?)@@`)
	backquoteRaw = regexp.MustCompile("``([^']*?[^`])``")
)

// entities get decoded, "@<&copy;>@" is ©
func rawEntitiesRule(p *parser) {
	p.replace(rawEntities, func(m []string) string {
		return p.sourceToken(rawText(html.UnescapeString(m[1])), m[0])
	})
}

// Ends at the first @@ on the same line. Never starts right after an @,
// so "@@@a@@" is "@a".
func rawRule(p *parser) {
	p.replaceNotAfter(raw, '@', func(m []string) string {
		return p.sourceToken(rawText(m[1]), m[0])
	})
}

// no apostrophe allowed inside
func backquoteRawRule(p *parser) {
	p.replaceNotAfter(backquoteRaw, '`', func(m []string) string {
		return p.sourceToken(plainText(m[1]), m[0])
	})
}

// Poor man's (?<!c) lookbehind, Go's regexp doesn't have it.
func (p *parser) replaceNotAfter(re *regexp.Regexp, c byte, fn func(m []string) string) {
	s := p.src
	var b strings.Builder
	last, from := 0, 0
	for from <= len(s) {
		loc := re.FindStringSubmatchIndex(s[from:])
		if loc == nil {
			break
		}
		for i := range loc {
			if loc[i] >= 0 {
				loc[i] += from
			}
		}
		if loc[0] > 0 && s[loc[0]-1] == c {
			from = loc[0] + 1
			continue
		}
		m := make([]string, len(loc)/2)
		for i := range m {
			if loc[2*i] >= 0 {
				m[i] = s[loc[2*i]:loc[2*i+1]]
			}
		}
		b.WriteString(s[last:loc[0]])
		b.WriteString(fn(m))
		last, from = loc[1], loc[1]
		if loc[1] == loc[0] {
			from++ // an empty match must not stop the loop
		}
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

// eats one newline before it too
var comment = regexp.MustCompile(`(?s)\n?\[!--.*?--\]`)

func commentRule(p *parser) {
	p.src = comment.ReplaceAllString(p.src, "")
}

func joinLinesRule(p *parser) {
	p.src = strings.ReplaceAll(p.src, "\\\n", "")
}
