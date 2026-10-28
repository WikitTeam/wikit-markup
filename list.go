package wikitm

import "strings"

// listRule is "* " / "# " lists. One leading space per level.
//
// The first line has to start right at column 0. After that, same mark or
// indented "* "/"# " keeps going, anything else ends it. A blank line starts
// a new list, so does "# " right after a "* " list.
//
// Levels are weird on Wikidot and we copy that. Skipping levels opens one
// list per level (Tidy wraps them in items later). Going back up closes
// lists down to its level, and the item becomes whatevet kind that list
// is, mark doesn't matter. Other mark at the same level also just stays in
// the open list.
//
// Output is one line of placeholders + item text, later rules only see the
// item text.
func listRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		if (i > 0 && s[i-1] != '\n') || !isListMark(s, i) {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		end := listEnd(s, i)
		if end < 0 {
			break
		}
		b.WriteString(s[last:i])
		b.WriteString("\n\n")
		b.WriteString(p.listTokens(s[i:end]))
		b.WriteString("\n\n")
		last = end + 1 // the line break after the list is replaced too
		i = last
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

func isListMark(s string, i int) bool {
	return i+1 < len(s) && (s[i] == '*' || s[i] == '#') && s[i+1] == ' '
}

func listEnd(s string, start int) int {
	mark := s[start]
	for i := start; ; {
		nl := strings.IndexByte(s[i:], '\n')
		if nl < 0 {
			return -1
		}
		nl += i
		next := nl + 1
		switch {
		case next+1 < len(s) && s[next] == mark && s[next+1] == ' ':
		case next < len(s) && s[next] == ' ' && continuesList(s, next):
		default:
			return nl
		}
		i = next
	}
}

func continuesList(s string, i int) bool {
	for i < len(s) && s[i] == ' ' {
		i++
	}
	return i < len(s) && (s[i] == '\n' || isListMark(s, i))
}

func (p *parser) listTokens(lines string) string {
	var b strings.Builder
	var stack []byte            // the mark of each open list
	counts := make(map[int]int) // items so far on each level, minus one
	for _, line := range strings.Split(lines, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if !isListMark(line, indent) {
			continue
		}
		level := indent + 1
		mark := line[indent]
		text := line[indent+2:]
		for level > len(stack) {
			stack = append(stack, mark)
			b.WriteString(p.addToken(blockHTML(listOpen(mark))))
		}
		for len(stack) > level {
			top := len(stack) - 1
			b.WriteString(p.addToken(blockHTML("</li>\n" + listClose(stack[top]))))
			stack = stack[:top]
			delete(counts, top+1)
		}
		if n, ok := counts[level]; ok {
			counts[level] = n + 1
		} else {
			counts[level] = 0
		}
		item := "\n<li>"
		if counts[level] > 0 {
			item = "</li>" + item
		}
		b.WriteString(p.addToken(blockHTML(item)))
		b.WriteString(text)
	}
	for len(stack) > 0 {
		top := len(stack) - 1
		b.WriteString(p.addToken(blockHTML("</li>\n" + listClose(stack[top]))))
		stack = stack[:top]
	}
	return b.String()
}

// deflistRule, ": term : definition" lines.
//
// Blank lines don't end the list, only a line that isn't ": " does. The
// term runs to the next " : " and that can be on a later line (": a :"
// alone pulls the next line into the term). Definition = rest of that line.
// Lines that don't fit get dropped.
func deflistRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		if i == 0 || s[i-1] != '\n' || !strings.HasPrefix(s[i:], ": ") {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		end := deflistEnd(s, i)
		if end < 0 {
			break
		}
		b.WriteString(s[last : i-1]) // the line break before the list is replaced
		b.WriteString("\n")
		b.WriteString(p.deflistTokens(s[i:end]))
		b.WriteString("\n\n")
		last = end + 1
		i = last
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

func deflistEnd(s string, start int) int {
	for i := start; ; {
		nl := strings.IndexByte(s[i:], '\n')
		if nl < 0 {
			return -1
		}
		nl += i
		rest := s[nl+1:]
		if !strings.HasPrefix(rest, ": ") && !strings.HasPrefix(rest, "\n") {
			return nl
		}
		i = nl + 1
	}
}

func (p *parser) deflistTokens(block string) string {
	var b strings.Builder
	b.WriteString(p.addToken(blockHTML("<dl>")))
	for i := 0; i < len(block); {
		if (i > 0 && block[i-1] != '\n') || !strings.HasPrefix(block[i:], ": ") {
			next := strings.IndexByte(block[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		sep := strings.Index(block[i+2:], " : ")
		if sep < 0 {
			break
		}
		sep += i + 2
		defEnd := strings.IndexByte(block[sep+3:], '\n')
		if defEnd < 0 {
			defEnd = len(block)
		} else {
			defEnd += sep + 3
		}
		b.WriteString(p.addToken(blockHTML("<dt>")))
		b.WriteString(trimSpace(block[i+2 : sep]))
		b.WriteString(p.addToken(blockHTML("</dt>")))
		b.WriteString(p.addToken(blockHTML("<dd>")))
		b.WriteString(trimSpace(block[sep+3 : defEnd]))
		b.WriteString(p.addToken(blockHTML("</dd>")))
		i = defEnd
	}
	b.WriteString(p.addToken(blockHTML("</dl>")))
	return b.String()
}

func listOpen(mark byte) string {
	if mark == '#' {
		return "<ol>"
	}
	return "<ul>"
}

func listClose(mark byte) string {
	if mark == '#' {
		return "</ol>"
	}
	return "</ul>"
}
