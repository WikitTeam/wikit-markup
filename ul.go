package wikitm

import (
	"regexp"
	"strings"
)

var (
	// 1: "/", 2: ul|ol, 3: "_", 4: attrs
	listBlockTag = regexp.MustCompile(`(?i)\[\[(/)?(ul|ol)(_)?(\s[^\]]*)?\]\]`)
	// 1: "/", 2: attrs
	itemTag = regexp.MustCompile(`(?i)\[\[(/)?li(\s[^\]]*)?\]\]`)
)

// listBlockRule does [[ul]]/[[ol]] with [[li]]. Has to run before the line
// break rule.
//
// These can go anywhere, mid-line too, and nest. [[li]] only counts directly
// inside one. Whitespace around the tags is eaten, plus one char after
// [[/ul]], so a second newline there still gives a <br />.
//
// The paragraph rule doesn't treat these as blocks. Text before [[ul]] on the
// same line gets a <p> and Tidy closes it at the list. Stray text between
// items is left for Tidy to move into the previous item.
func listBlockRule(p *parser) {
	// innermost first, outer ones then only see placeholders
	for {
		start, end, ok := innermostListBlock(p.src)
		if !ok {
			return
		}
		p.src = p.src[:start.start] + p.listBlock(start, end) + p.src[end.end:]
	}
}

type tagLoc struct {
	start, end int
	name       string // "ul" or "ol", lower case
	underscore bool   // [[ul_]]
	attrs      string
}

// end includes one whitespace char after the end tag
func innermostListBlock(s string) (start, end tagLoc, ok bool) {
	var open []tagLoc
	for _, m := range listBlockTag.FindAllStringSubmatchIndex(s, -1) {
		t := tagLoc{start: m[0], end: m[1], name: strings.ToLower(s[m[4]:m[5]]), underscore: m[6] >= 0}
		if m[8] >= 0 {
			t.attrs = s[m[8]:m[9]]
		}
		if m[2] < 0 {
			open = append(open, t)
			continue
		}
		if len(open) == 0 || open[len(open)-1].name != t.name {
			continue
		}
		start := open[len(open)-1]
		// one whitespace char, or all of it for [[ul_]]
		for t.end < len(s) && isPHPSpace(s[t.end]) {
			t.end++
			if !start.underscore {
				break
			}
		}
		return start, t, true
	}
	return tagLoc{}, tagLoc{}, false
}

func (p *parser) listBlock(start, end tagLoc) string {
	body := strings.TrimLeft(p.src[start.end:end.start], phpSpaces)
	body = strings.TrimRight(body, phpSpaces)
	var b strings.Builder
	b.WriteString(p.addToken(literal("<" + start.name + attrString(parseAttrs(start.name, start.attrs)) + ">")))
	for {
		item, ok := firstItem(body)
		if !ok {
			b.WriteString(body)
			break
		}
		b.WriteString(strings.TrimRight(body[:item.start], phpSpaces))
		b.WriteString(p.addToken(literal("<li" + attrString(parseAttrs("li", item.attrs)) + ">")))
		b.WriteString(strings.TrimLeft(body[item.bodyStart:item.bodyEnd], phpSpaces))
		b.WriteString(p.addToken(literal("</li>")))
		body = body[item.end:]
	}
	b.WriteString(p.addToken(literal("</" + start.name + ">")))
	return b.String()
}

type listItem struct {
	start, end         int
	bodyStart, bodyEnd int
	attrs              string
}

// balanced, an item can contain [[li]] text
func firstItem(s string) (listItem, bool) {
	tags := itemTag.FindAllStringSubmatchIndex(s, -1)
	for k, m := range tags {
		if m[2] >= 0 {
			continue
		}
		depth := 0
		for _, e := range tags[k+1:] {
			if e[2] < 0 {
				depth++
				continue
			}
			if depth > 0 {
				depth--
				continue
			}
			it := listItem{start: m[0], bodyStart: m[1], bodyEnd: e[0], end: e[1]}
			if m[4] >= 0 {
				it.attrs = s[m[4]:m[5]]
			}
			return it, true
		}
	}
	return listItem{}, false
}
