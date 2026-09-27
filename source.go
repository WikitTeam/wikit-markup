package wikitm

import (
	"regexp"
	"strings"
)

var (
	whitespaceLine = regexp.MustCompile(`(?m)^\s+$`)
	manyNewlines   = regexp.MustCompile(`(\n *){3,}`)
)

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
