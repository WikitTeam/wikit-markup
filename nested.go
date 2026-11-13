package wikitm

import (
	"regexp"
	"strings"
)

// Blocks that can contain themselves, [[span]]a[[span]]b[[/span]]c[[/span]].
// The body is lazy, but a complete inner block counts as one piece, so the
// outer block ends at its own end tag. Go's regexp can't recurse, hence
// all this.

type nestedPattern struct {
	head      *regexp.Regexp
	lineStart bool
	// -1 if no end tag at s[i:]. head = start tag groups, some end tags
	// have to repeat part of the start tag
	end func(s string, i int, head []string) int
}

type nestedMatch struct {
	start, end int      // the whole block, s[start:end]
	head       []string // the start tag and its groups
	body       string   // the text between start and end tag
}

// memoized per position, each position gets looked at once
type matcher struct {
	s    string
	p    *nestedPattern
	full map[int]*nestedMatch // block starting at a position; nil if none
	body map[string]map[int][2]int
}

func newMatcher(s string, p *nestedPattern) *matcher {
	return &matcher{s: s, p: p, full: map[int]*nestedMatch{}, body: map[string]map[int][2]int{}}
}

func (m *matcher) at(i int) *nestedMatch {
	if found, ok := m.full[i]; ok {
		return found
	}
	m.full[i] = nil // a block cannot contain itself at the same position
	if m.p.lineStart && i > 0 && m.s[i-1] != '\n' {
		return nil
	}
	loc := m.p.head.FindStringSubmatchIndex(m.s[i:])
	if loc == nil {
		return nil
	}
	head := make([]string, len(loc)/2)
	for k := range head {
		if loc[2*k] >= 0 {
			head[k] = m.s[i+loc[2*k] : i+loc[2*k+1]]
		}
	}
	bodyStart := i + loc[1]
	bodyEnd, end := m.findEnd(bodyStart, head)
	if end < 0 {
		return nil
	}
	found := &nestedMatch{start: i, end: end, head: head, body: m.s[bodyStart:bodyEnd]}
	m.full[i] = found
	return found
}

// body end, tag end. -1, -1 if none
func (m *matcher) findEnd(j int, head []string) (int, int) {
	key := strings.Join(head, "\x00")
	memo := m.body[key]
	if memo == nil {
		memo = map[int][2]int{}
		m.body[key] = memo
	}
	if r, ok := memo[j]; ok {
		return r[0], r[1]
	}
	memo[j] = [2]int{-1, -1}
	for k := j; k < len(m.s); k = nextCandidate(m.s, k+1) {
		if end := m.p.end(m.s, k, head); end >= 0 {
			memo[j] = [2]int{k, end}
			return k, end
		}
		if inner := m.at(k); inner != nil {
			if bodyEnd, end := m.findEnd(inner.end, head); end >= 0 {
				memo[j] = [2]int{bodyEnd, end}
				return bodyEnd, end
			}
		}
	}
	return -1, -1
}

// skip ahead to the next "[[" or line start
func nextCandidate(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	k := strings.IndexAny(s[i:], "[\n")
	if k < 0 {
		return len(s)
	}
	return i + k
}

// replaceNested runs until nothing changes. Outer blocks first, the inner
// ones get picked up next pass. fn can return the match unchanged to skip.
func (p *parser) replaceNested(pat *nestedPattern, fn func(m *nestedMatch) string) {
	// every pass eats at least one start tag, the cap is just in case
	for pass := 0; pass < 10000; pass++ {
		s := p.src
		m := newMatcher(s, pat)
		var b strings.Builder
		last, changed := 0, false
		for i := nextCandidate(s, 0); i < len(s); {
			found := m.at(i)
			if found == nil {
				i = nextCandidate(s, i+1)
				continue
			}
			out := fn(found)
			if out != s[found.start:found.end] {
				changed = true
			}
			b.WriteString(s[last:found.start])
			b.WriteString(out)
			last = found.end
			i = nextCandidate(s, found.end)
		}
		if !changed {
			return
		}
		b.WriteString(s[last:])
		p.src = b.String()
	}
}

// fixed end tag like "[[/span]]", case insensitive, then any of trail
func endTag(tag string, trail string) func(string, int, []string) int {
	return func(s string, i int, _ []string) int {
		if len(s)-i < len(tag) || !strings.EqualFold(s[i:i+len(tag)], tag) {
			return -1
		}
		end := i + len(tag)
		for end < len(s) && strings.IndexByte(trail, s[end]) >= 0 {
			end++
		}
		return end
	}
}
