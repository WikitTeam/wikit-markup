package wikitm

import (
	"regexp"
	"strings"
)

// lines starting with these don't get a <p>
type blockStart string

func (b blockStart) html(*parser) string { return string(b) }
func (blockStart) block()                {}

type blockEnd string

func (b blockEnd) html(*parser) string { return string(b) }
func (blockEnd) block()                {}

// Wikidot strips whitespace between [[/div]] and the next [[div
var divGap = regexp.MustCompile(`(?is)\[\[/div\]\]\s*?\[\[div`)

func divGapRule(p *parser) {
	p.src = divGap.ReplaceAllString(p.src, "[[/div]][[div")
}

var divPattern = &nestedPattern{
	// Start tag must end its line. The newline before it is part of the
	// match and gets doubled, that's what puts the div in a new paragraph.
	head: regexp.MustCompile(`(?is)^(\n)?\[\[div(_)?(\s.*?)?\]\] *\n`),
	end:  endTag("[[/div]]", " "),
}

// divRule puts blank lines around the body so it gets its own paragraphs.
//
// [[div_]] only drops the newlines at the edges, first and last line stick
// to the tags and get no <p>. Middle ones still do, "a⏎⏎b⏎⏎c" is
// a, <p>b</p>, c.
func divRule(p *parser) {
	p.replaceNested(divPattern, func(m *nestedMatch) string {
		open := p.addToken(blockStart("<div" + attrString(parseAttrs("div", m.head[3])) + ">"))
		close := p.addToken(blockEnd("</div>"))
		if m.head[2] == "_" {
			return m.head[1] + m.head[1] + open + strings.Trim(m.body, "\n") + close
		}
		return m.head[1] + m.head[1] + open + "\n\n" + m.body + "\n\n" + close
	})
}

var alignPattern = &nestedPattern{
	head:      regexp.MustCompile(`^\[\[(=|<|>|==)\]\]\n`),
	lineStart: true,
	// [[/=]] for [[=]] etc., alone on its line
	end: func(s string, i int, head []string) int {
		tag := "[[/" + head[1] + "]]"
		if !strings.HasPrefix(s[i:], tag) {
			return -1
		}
		end := i + len(tag)
		if end < len(s) && s[end] != '\n' {
			return -1
		}
		return end
	},
}

var alignNames = map[string]string{"=": "center", "<": "left", ">": "right", "==": "justify"}

// [[=]] [[<]] [[>]] [[==]]
func alignRule(p *parser) {
	p.replaceNested(alignPattern, func(m *nestedMatch) string {
		// text right before stays in its <p>, Tidy closes it ("x⏎[[=]]" -> <p>x<br></p>)
		open := p.addToken(lineStartBlock(`<div style="text-align: ` + alignNames[m.head[1]] + `;">`))
		close := p.addToken(blockEnd("</div>"))
		return open + "\n\n" + m.body + "\n\n" + close
	})
}
