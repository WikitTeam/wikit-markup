package wikitm

import "strings"

// A saved Wikidot page that includes itself shows 10 copies (the editor
// preview stops at 5). Include yourself twice and it doubles each round,
// 1024 copies by the end.
const defaultIncludeDepth = 10

// Depth alone doesn't stop the blowup above, hence a size cap too.
// 8 MB, real pages are way under.
const defaultIncludeLimit = 8 << 20

// includeRule pastes the source of each [[include page var=value | ...]]
// in place. Runs first, the rest of the rules never know it was included.
//
// The tag has to start a line and its ]] has to end one, params can span
// lines. var=value is replaced in order, the first of two same names wins.
// Unset {$var} stays. The included text gets a blank line before and after.
// Repeat until nothing's left or we hit the depth. Leftovers stay as text.
//
// The size limit is ours, Wikidot doesn't have one.
func includeRule(p *parser) {
	depth := p.opts.IncludeDepth
	if depth <= 0 {
		depth = defaultIncludeDepth
	}
	for range depth {
		if !p.expandIncludes() {
			return
		}
	}
}

type includeTag struct {
	start, end int    // src[start:end]
	name       string // trimmed
	params     string // everything between the name and "]]"
}

// One round. Returns false when another round is pointless.
func (p *parser) expandIncludes() bool {
	tags := findIncludes(p.src)
	if len(tags) == 0 {
		return false
	}
	for _, t := range tags {
		p.included = append(p.included, t.name)
	}
	sources := p.includeSources(tags)
	limit := p.opts.IncludeLimit
	if limit <= 0 {
		limit = defaultIncludeLimit
	}

	var b strings.Builder
	last := 0
	size := len(p.src)
	for _, t := range tags {
		// no host, no pages. include just vanishes (like modules do)
		text := ""
		if p.opts.Includes != nil {
			if src, found := sources[t.name]; found {
				text = substitute(cutNoinclude(plainSpaces(src)), t.params)
			} else {
				text = p.opts.Includes.IncludeError(t.name)
			}
		}
		size += len(text) + 4 - (t.end - t.start)
		if size > limit {
			if last == 0 {
				return false
			}
			b.WriteString(p.src[last:])
			p.src = b.String()
			return false
		}
		b.WriteString(p.src[last:t.start])
		b.WriteString("\n\n")
		b.WriteString(text)
		b.WriteString("\n\n")
		last = t.end
	}
	b.WriteString(p.src[last:])
	p.src = b.String()
	return true
}

func (p *parser) includeSources(tags []includeTag) map[string]string {
	if p.opts.Includes == nil {
		return nil
	}
	var names []string
	seen := make(map[string]bool)
	for _, t := range tags {
		if !seen[t.name] {
			seen[t.name] = true
			names = append(names, t.name)
		}
	}
	return p.opts.Includes.IncludeSources(names)
}

func findIncludes(s string) []includeTag {
	const head = "[[include "
	var tags []includeTag
	for i := 0; i+len(head) <= len(s); {
		if (i > 0 && s[i-1] != '\n') || !strings.EqualFold(s[i:i+len(head)], head) {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		t, ok := readInclude(s, i, i+len(head))
		if !ok {
			i++
			continue
		}
		tags = append(tags, t)
		i = t.end
	}
	return tags
}

// readInclude parses the tag at s[start:], name starting at s[from].
//
// Name chars are letters, digits, "-", ":" and whitespace (yes, whitespace).
// The name ends at the first whitespace, then params run to the first ]]
// at a line end. Weird but that's Wikidot, "[[include a:  b ]]" is page
// "a:" with params "  b ".
func readInclude(s string, start, from int) (includeTag, bool) {
	for n := from; n < len(s) && isIncludeNameByte(s[n]); n++ {
		k := n + 1
		if k < len(s) && isPHPSpace(s[k]) {
			e := closeAtLineEnd(s, k+1)
			if e < 0 {
				// no line-ending ]] anywhere after, give up
				return includeTag{}, false
			}
			return includeTag{start: start, end: e + 2, name: phpTrim(s[from:k]), params: s[k:e]}, true
		}
		if strings.HasPrefix(s[k:], "]]") && endsLine(s, k+2) {
			return includeTag{start: start, end: k + 2, name: phpTrim(s[from:k])}, true
		}
	}
	return includeTag{}, false
}

func closeAtLineEnd(s string, from int) int {
	for i := from; ; {
		k := strings.Index(s[i:], "]]")
		if k < 0 {
			return -1
		}
		i += k
		if endsLine(s, i+2) {
			return i
		}
		i++
	}
}

func endsLine(s string, i int) bool {
	rest := s[i:]
	return rest == "" || rest[0] == '\n' || strings.HasPrefix(rest, "\r\n")
}

func isIncludeNameByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' ||
		c == '-' || c == ':' || isPHPSpace(c)
}

// PHP's \s without /u
func isPHPSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// substitute fills in {$var}s. Pieces without "=", with an empty name or
// value, or with a name outside [A-Za-z0-9_-] are ignored.
func substitute(src, params string) string {
	out := src
	for piece := range strings.SplitSeq(params, "|") {
		name, value, found := strings.Cut(piece, "=")
		if !found {
			continue
		}
		name, value = phpTrim(name), phpTrim(value)
		if name == "" || value == "" || !isVariableName(name) {
			continue
		}
		out = strings.ReplaceAll(out, "{$"+name+"}", value)
	}
	return out
}

func isVariableName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return s != ""
}
