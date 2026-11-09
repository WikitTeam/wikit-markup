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
		b.WriteString(p.addToken(recordedBlock{codeBlock(body, args), func(p *parser) {
			p.codeBlocks = append(p.codeBlocks, block)
		}}))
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
	loc := codeTag.FindStringSubmatchIndex(s[from:])
	if loc == nil {
		return 0, 0, false
	}
	start, end := from+loc[0], from+loc[1]
	switch {
	case loc[2] >= 0 && (end == len(s) || isPHPSpace(s[end])):
		return start, end, true
	case loc[2] < 0 && (start == 0 || s[start-1] == '\n'):
		// nested block, but only if we can still close after it
		if _, nestedEnd, found := codeBodyEnd(s, end); found {
			if be, te, ok := codeBodyEnd(s, nestedEnd); ok {
				return be, te, true
			}
		}
	}
	// just text then
	return codeBodyEnd(s, start+1)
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
