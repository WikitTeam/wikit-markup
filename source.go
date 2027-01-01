package wikitm

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	// ASCII whitespace only, a line of U+3000 isn't blank
	whitespaceLine   = regexp.MustCompile(`(?m)^[ \t\n\v\f\r]+$`)
	manyNewlines     = regexp.MustCompile(`(\n *){3,}`)
	sourceViewSpaces = regexp.MustCompile(`(?m)^\x{00a0}+|\x{00a0}{2,}`)
)

// Wikidot's source view shows leading spaces and runs of 2+ as &nbsp;. Pages
// copied or backed up from it have U+00A0 there and nested lists etc. break.
// A lone one mid-line is the author's, we leave it.
func plainSpacesRule(p *parser) {
	p.src = plainSpaces(p.src)
}

func plainSpaces(s string) string {
	if !strings.ContainsRune(s, '\u00a0') {
		return s
	}
	return sourceViewSpaces.ReplaceAllStringFunc(s, func(m string) string {
		return strings.Repeat(" ", utf8.RuneCountInString(m))
	})
}

// cleanSourceRule normalizes newlines and tabs, empties blank lines and
// squeezes runs of them. Also pads with newlines, so ^ and $ rules work at
// the very start and end of the page.
func cleanSourceRule(p *parser) {
	s := strings.ReplaceAll(p.src, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = whitespaceLine.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\t", "    ")
	s = "\n" + s + "\n\n"
	// "üü" is left alone, see the source/double-u-umlaut case
	p.src = manyNewlines.ReplaceAllString(s, "\n\n")
}
