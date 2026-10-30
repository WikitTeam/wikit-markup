package wikitm

import "strings"

// quoteRule, "> " lines, more > = deeper. ">a" or a lone ">" without the
// space gets dropped entirely. Text stays in the source so it still gets
// paragraphs and everything.
func quoteRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 1; i < len(s); {
		if s[i-1] != '\n' || s[i] != '>' {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		end := quoteEnd(s, i)
		if end < 0 {
			break
		}
		b.WriteString(s[last : i-1]) // the line breaks around the quote are replaced
		b.WriteString("\n")
		b.WriteString(p.quoteText(s[i : end+1]))
		b.WriteString("\n\n")
		last = end + 1
		i = last
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

func quoteEnd(s string, start int) int {
	for i := start; ; {
		nl := strings.IndexByte(s[i:], '\n')
		if nl < 0 {
			return -1
		}
		nl += i
		if nl+1 >= len(s) || s[nl+1] != '>' {
			return nl
		}
		i = nl + 1
	}
}

func (p *parser) quoteText(lines string) string {
	var b strings.Builder
	depth := 0
	for _, line := range strings.SplitAfter(lines, "\n") {
		level := len(line) - len(strings.TrimLeft(line, ">"))
		if level == 0 || level >= len(line) || line[level] != ' ' {
			continue
		}
		for depth < level {
			depth++
			b.WriteString("\n" + p.addToken(blockStart("<blockquote>")) + "\n\n")
		}
		for depth > level {
			depth--
			b.WriteString("\n\n" + p.addToken(blockEnd("</blockquote>")) + "\n\n")
		}
		b.WriteString(line[level+1:])
	}
	b.WriteString("\n")
	for ; depth > 0; depth-- {
		b.WriteString(p.addToken(blockEnd("</blockquote>")))
	}
	return b.String()
}
