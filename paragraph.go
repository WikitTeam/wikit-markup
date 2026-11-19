package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

const lineBreak literal = "<br />\n"

// brRule makes every lone newline a <br />. After this the only
// newlines left are paragraph breaks, one paragraph = one line.
func brRule(p *parser) {
	s := p.src
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		single := s[i] == '\n' && i > 0 && s[i-1] != '\n' &&
			(i+1 == len(s) || s[i+1] != '\n')
		if single {
			b.WriteString(p.addToken(lineBreak))
			continue
		}
		b.WriteByte(s[i])
	}
	p.src = b.String()
}

// a line and then a blank line
var paragraphLine = regexp.MustCompile(`(?m)^.*?\n[ \t\n\v\f\r]*?\n`)

// Anywhere in a line keeps the whole line out of <p>.
// "text [[image x.png]] text" gets no paragraph.
type blockToken interface {
	token
	block()
}

// like blockToken but only counts at the start of the line ([[a_]])
type lineStartBlock string

func (l lineStartBlock) html(*parser) string { return string(l) }

func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0b")
}

func paragraphRule(p *parser) {
	p.src = paragraphLine.ReplaceAllStringFunc(p.src, func(m string) string {
		text := phpTrim(m)
		if text == "" {
			return ""
		}
		if t, ok := p.leadingToken(m); ok {
			if _, isLeading := t.(lineStartBlock); isLeading {
				return m
			}
		}
		if p.hasBlockToken(m) {
			return m
		}
		return p.addToken(literal("<p>")) + text + p.addToken(literal("</p>\n\n")) + "\n\n"
	})
}

func (p *parser) hasBlockToken(s string) bool {
	for {
		i := strings.IndexRune(s, tokenMark)
		if i < 0 {
			return false
		}
		if t, ok := p.leadingToken(s[i:]); ok {
			if _, isBlock := t.(blockToken); isBlock {
				return true
			}
		}
		s = s[i+len(string(tokenMark)):]
		j := strings.IndexRune(s, tokenMark)
		if j < 0 {
			return false
		}
		s = s[j+len(string(tokenMark)):]
	}
}

func (p *parser) leadingToken(s string) (token, bool) {
	rest, ok := strings.CutPrefix(s, string(tokenMark))
	if !ok {
		return nil, false
	}
	idText, _, ok := strings.Cut(rest, string(tokenMark))
	if !ok {
		return nil, false
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id < 0 || id >= len(p.tokens) {
		return nil, false
	}
	return p.tokens[id], true
}

// drop all remaining newlines, output newlines only come from token HTML
func dropNewlinesRule(p *parser) {
	p.src = strings.ReplaceAll(p.src, "\n", "")
}
