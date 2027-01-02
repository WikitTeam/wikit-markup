package wikitm

import (
	"regexp"
	"strings"
)

var (
	// Wikidot wants a module alone on its line. We allow them anywhere,
	// hosts can do buttons as modules and people put those side by side.
	moduleName  = regexp.MustCompile(`(?i)^\[\[module\s+([a-z0-9_\-/]+)`)
	moduleParam = regexp.MustCompile(`([a-zA-Z0-9_\-]+)\s*=\s*"((?:[^"\\]|\\.)*)"`)
)

// Wikidot ends the tag at the first ]]. We allow ]] inside quotes (for
// [[#if]] in params) and ends at the first ]] outside them. If the quoting
// looks broken we fall back to Wikidot, a missing quote shouldn't eat the
// rest of the page.
func moduleHead(s string) (name, params string, end int, ok bool) {
	loc := moduleName.FindStringSubmatchIndex(s)
	if loc == nil {
		return "", "", 0, false
	}
	name, rest := s[loc[2]:loc[3]], s[loc[1]:]
	if strings.HasPrefix(rest, "]]") {
		return name, "", loc[1] + 2, true
	}
	if rest == "" || !isTagSpace(rest[0]) {
		return "", "", 0, false
	}
	n, ok := quotedParamsEnd(rest)
	if !ok {
		if n = strings.Index(rest, "]]"); n < 0 {
			return "", "", 0, false
		}
	}
	return name, rest[:n], loc[1] + n + 2, true
}

// quotedParamsEnd skips over quoted values to find the closing ]]. Bails on
// anything that doesn't look like key="value" pairs.
func quotedParamsEnd(s string) (int, bool) {
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "]]"):
			return i, true
		case strings.HasPrefix(s[i:], "[["):
			return 0, false
		case s[i] == '"':
			j, ok := closingQuote(s, i+1)
			if !ok {
				return 0, false
			}
			after := s[j+1:]
			if after != "" && !isTagSpace(after[0]) && !strings.HasPrefix(after, "]]") {
				return 0, false
			}
			i = j
		}
	}
	return 0, false
}

// Backslash escapes the next char except a newline, same as moduleParam.
// Never runs past the next [[module, or a page full of tags with stray
// quotes goes quadratic.
func closingQuote(s string, from int) (int, bool) {
	const next = "[[module"
	for i := from; i < len(s); i++ {
		switch s[i] {
		case '[':
			if len(s)-i >= len(next) && strings.EqualFold(s[i:i+len(next)], next) {
				return 0, false
			}
		case '\\':
			if i+1 < len(s) && s[i+1] != '\n' {
				i++
			}
		case '"':
			return i, true
		}
	}
	return 0, false
}

func isTagSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

// host-rendered, goes in after Tidy
// asked late on purpose, a module in a false [[iftags]] must not run!!!!!
type moduleOutput struct{ get func() string }

func (m moduleOutput) html(p *parser) string {
	if m.get == nil {
		return p.deferHTML("")
	}
	return p.deferHTML(m.get())
}

// ask once even if the token shows up twice
func once(f func() string) func() string {
	done, out := false, ""
	return func() string {
		if !done {
			done, out = true, f()
		}
		return out
	}
}

// block output, the paragraph rule leaves it alone
type blockModule struct{ moduleOutput }

func (blockModule) block() {}

// Whether a module has a body is up to the host. Bodies can nest, Wikidot's
// can't. No host = it has a body if there's an end tag.
func moduleRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		k := strings.Index(s[i:], "[[")
		if k < 0 {
			break
		}
		i += k
		name, params, n, ok := moduleHead(s[i:])
		if !ok {
			i++
			continue
		}
		end := i + n
		if !p.moduleIsInline(name) {
			// eat the rest of the line if it's blank
			rest := strings.TrimLeft(s[end:], " ")
			if strings.HasPrefix(rest, "\n") {
				end = len(s) - len(rest) + 1
			}
		}
		body := ""
		if p.moduleHasBody(name) {
			if bodyEnd, tagEnd, ok := p.moduleBodyEnd(s, end); ok {
				// [[html]] and raw already ran, give the host the source back
				// (with [[html]] on Wikidot there'd be no body at all here)
				body = p.restoreSources(strings.TrimSpace(s[end:bodyEnd]))
				end = tagEnd
			}
		}
		b.WriteString(s[last:i])
		b.WriteString(p.moduleToken(name, params, body))
		last = end
		i = end
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

// moduleBodyEnd finds the matching [[/module]], skipping nested bodies.
// Linear, one tag at a time. Start tags go through moduleHead too, otherwise
// this and moduleRule could disagree on where a tag ends.
func (p *parser) moduleBodyEnd(s string, from int) (bodyEnd, tagEnd int, ok bool) {
	const endTag = "[[/module]]"
	depth := 0
	for i := from; i < len(s); {
		k := strings.Index(s[i:], "[[")
		if k < 0 {
			break
		}
		i += k
		if len(s)-i >= len(endTag) && strings.EqualFold(s[i:i+len(endTag)], endTag) {
			if depth == 0 {
				return i, i + len(endTag), true
			}
			depth--
			i += len(endTag)
			continue
		}
		if name, _, n, ok := moduleHead(s[i:]); ok {
			if p.moduleHasBody(name) {
				depth++
			}
			i += n
			continue
		}
		i++
	}
	return 0, 0, false
}

func (p *parser) moduleHasBody(name string) bool {
	if p.opts.Modules == nil {
		return true
	}
	return p.opts.Modules.ModuleHasBody(name)
}

func (p *parser) moduleIsInline(name string) bool {
	return p.opts.Modules != nil && p.opts.Modules.ModuleIsInline(name)
}

func (p *parser) moduleToken(name, params, body string) string {
	m := p.opts.Modules
	if m == nil {
		// No host, nothing to render
		return "\n\n" + p.addToken(blockModule{}) + "\n\n"
	}
	out := moduleOutput{get: once(func() string {
		return m.RenderModule(name, parseModuleParams(p.restoreSources(params)), body)
	})}
	if p.moduleIsInline(name) {
		return p.addToken(out)
	}
	return "\n\n" + p.addToken(blockModule{out}) + "\n\n"
}

// no attribute filtering here, the module decides what's ok
func parseModuleParams(s string) map[string]string {
	params := map[string]string{}
	for _, m := range moduleParam.FindAllStringSubmatch(s, -1) {
		params[m[1]] = unescapeQuotes(m[2])
	}
	return params
}
