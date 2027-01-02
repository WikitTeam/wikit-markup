package wikitm

import (
	"regexp"
	"strings"
)

var (
	codeStart = regexp.MustCompile(`(?i)^\[\[code(\s[^\]]*)?\]\]`)
	// group 1 is the "/" of an end tag
	codeTag = regexp.MustCompile(`(?im)^\[\[code(?:\s[^\]]*)?\]\]|\[\[(/)code\]\]`)
	// unquoted values don't count, same as everywhere else
	codeType     = regexp.MustCompile(`(?i)(?:^|\s)type="([^"]*)"`)
	languageName = regexp.MustCompile(`^[a-z0-9_+#.-]+$`)
)

// codeRule runs before everything except include and cleanSource. Nothing
// inside gets parsed.
//
// Start tag at line start. The end tag can be anywhere as long as whitespace
// or EOF follows, "[[/code]]x" doesn't close. No end tag, no block.
//
// We don't highlight. type="css" -> class "language-css" and the frontend
// handles it (Wikidot does a few languages server side).
func codeRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		if (i > 0 && s[i-1] != '\n') || !strings.HasPrefix(s[i:], "[[") {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		head := codeStart.FindStringSubmatchIndex(s[i:])
		if head == nil {
			i++
			continue
		}
		args := ""
		if head[2] >= 0 {
			args = s[i+head[2] : i+head[3]]
		}
		bodyStart := i + head[1]
		bodyEnd, tagEnd, ok := codeBodyEnd(s, bodyStart)
		if !ok {
			i++
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString("\n\n")
		body := trimCode(s[bodyStart:bodyEnd])
		block := CodeBlock{Type: codeTypeOf(args), Text: body}
		b.WriteString(p.sourceToken(recordedBlock{codeBlock(body, args), func(p *parser) {
			p.codeBlocks = append(p.codeBlocks, block)
		}}, s[i:tagEnd]))
		// keep the whitespace char after the end tag
		last = tagEnd
		i = tagEnd
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

// codeBodyEnd backtracks the way Wikidot does. A start tag at line start is
// tried as a nested block first. If the outer body then never closes, it
// was just text. "[[code]]⏎[[code]]⏎x⏎[[/code]]" is one
// block with "[[code]]" as its first line.
func codeBodyEnd(s string, from int) (bodyEnd, tagEnd int, ok bool) {
	c := &codeScan{s: s, memo: map[int][3]int{}}
	return c.scan(from)
}

// cache per position, otherwise lots of [[code]] tags make this quadratic
type codeScan struct {
	s    string
	memo map[int][3]int // position -> body end, tag end, found (1 or 0)
}

func (c *codeScan) scan(i int) (bodyEnd, tagEnd int, ok bool) {
	if r, seen := c.memo[i]; seen {
		return r[0], r[1], r[2] == 1
	}
	c.memo[i] = [3]int{} // guards against a loop; the real answer follows
	s := c.s
	loc := codeTag.FindStringSubmatchIndex(s[i:])
	if loc == nil {
		return 0, 0, false
	}
	start, end := i+loc[0], i+loc[1]
	var r [3]int
	switch {
	case loc[2] >= 0 && (end == len(s) || isPHPSpace(s[end])):
		r = [3]int{start, end, 1}
	case loc[2] < 0 && (start == 0 || s[start-1] == '\n'):
		// nested block, but only if we can still close after it
		if _, nestedEnd, found := c.scan(end); found {
			if be, te, ok := c.scan(nestedEnd); ok {
				r = [3]int{be, te, 1}
				break
			}
		}
		fallthrough
	default:
		// just text then
		if be, te, ok := c.scan(start + 1); ok {
			r = [3]int{be, te, 1}
		}
	}
	c.memo[i] = r
	return r[0], r[1], r[2] == 1
}

func trimCode(body string) string {
	body = strings.TrimRight(body, phpSpaces)
	first := strings.IndexFunc(body, func(r rune) bool { return r > 0x7f || !isPHPSpace(byte(r)) })
	if first < 0 {
		return ""
	}
	return body[strings.LastIndexByte(body[:first], '\n')+1:]
}

func codeTypeOf(args string) string {
	if m := codeType.FindStringSubmatch(args); m != nil {
		return strings.ToLower(strings.TrimSpace(m[1]))
	}
	return ""
}

func codeBlock(body, args string) blockHTML {
	class := "code"
	if lang := codeTypeOf(args); languageName.MatchString(lang) {
		class += " language-" + lang
	}
	if body == "" {
		return blockHTML(`<div class="` + class + `"></div>`)
	}
	return blockHTML(`<div class="` + class + `">` + "\n<pre><code>" + escaper.Replace(body) + "</code></pre></div>")
}
