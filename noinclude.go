package wikitm

import (
	"regexp"
	"strings"
)

// [[noinclude]] / [[/noinclude]] alone on a line, any case, loose spacing
var noincludeLine = regexp.MustCompile(`(?im)^[ \t]*\[\[[ \t]*(/?)[ \t]*noinclude[ \t]*\]\][ \t]*\r?$`)

// src[open:body] start tag line, src[body:close] inside, src[close:end] end
// tag line. Newlines included.
type noincludeSection struct{ open, body, close, end int }

// unpaired tags stay text
func noincludeSections(src string) []noincludeSection {
	if !strings.Contains(strings.ToLower(src), "noinclude") {
		return nil
	}
	var sections []noincludeSection
	open := -1
	for _, loc := range noincludeLine.FindAllStringSubmatchIndex(src, -1) {
		isEnd := loc[3] > loc[2]
		switch {
		case !isEnd && open < 0:
			open = loc[0]
		case isEnd && open >= 0:
			sections = append(sections, noincludeSection{
				open:  open,
				body:  lineEnd(src, open),
				close: loc[0],
				end:   lineEnd(src, loc[1]),
			})
			open = -1
		}
	}
	return sections
}

// noincludeRule is our syntax, Wikidot doesn't have it. On the page itself
// we just drop the tag lines. Included pages had their sections cut already
// (cutNoinclude), so anything left here is ours.
func noincludeRule(p *parser) {
	sections := noincludeSections(p.src)
	if len(sections) == 0 {
		return
	}
	var b strings.Builder
	last := 0
	for _, s := range sections {
		b.WriteString(p.src[last:s.open])
		b.WriteString(p.src[s.body:s.close])
		last = s.end
	}
	b.WriteString(p.src[last:])
	p.src = b.String()
}

func cutNoinclude(src string) string {
	sections := noincludeSections(src)
	if len(sections) == 0 {
		return src
	}
	var b strings.Builder
	last := 0
	for _, s := range sections {
		b.WriteString(src[last:s.open])
		last = s.end
	}
	b.WriteString(src[last:])
	return b.String()
}

func lineEnd(s string, i int) int {
	if k := strings.IndexByte(s[i:], '\n'); k >= 0 {
		return i + k + 1
	}
	return len(s)
}
