package wikitm

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Context is where the text gets shown. Decides what syntax is allowed.
type Context int

const (
	// PageContext is a normal page, everything works.
	PageContext Context = iota
	// MessageContext is a forum post. [[include]], [[module]], [[toc]], math
	// and the [[#if]] family stay as plain text. "page/file.png" works. A
	// bare "file.png" only works if Page.FullName says whose files to use.
	MessageContext
	// InlineContext is for short bits like a user profile. No [[...]] blocks,
	// just formatting, lists and links.
	InlineContext
)

// CodeBlock is the raw body of a [[code]] block.
type CodeBlock struct {
	Type string // type="..." lowercased, or ""
	Text string
}

// Result is the rendered page plus the stuff a host ususlly wants to know.
type Result struct {
	HTML string
	// Includes lists the pages [[include]] asked for. Raw names, deduped.
	Includes []string
	// Links are the link targets after Pages.PageName, deduped.
	Links []string
	// Code and HTMLBlocks are the [[code]] / [[html]] bodies in page order.
	// hosts usually serve these as separate files
	Code       []CodeBlock
	HTMLBlocks []string
}

// Render turns Wikit Markup into HTML.
//
// Never fails. Garbage in still gives you some HTML back.
func (o Options) Render(source string) string { return o.RenderAll(source).HTML }

// Render is Options{}.Render, for text with no site around it (no modules,
// no other pages). Never fails either.
func Render(source string) string { return Options{}.Render(source) }

// RenderAll is Render plus the includes, links and code/html blocks.
func (o Options) RenderAll(source string) Result {
	return o.run(source, false)
}

// Collect is for indexing. Every condition counts as true and both
// [[#if]]/[[#ifexpr]] branches are kept, the Result then has every code
// block, html block, link and include the page could ever show.
// Don't show the HTML to anyone, it's meaningless.
func (o Options) Collect(source string) Result {
	return o.run(source, true)
}

// TODO compile / fill-modules as two steps, so pages with ListPages etc.
// can be cached without going stale
func (o Options) run(source string, collect bool) Result {
	p := &parser{src: source, opts: o, collect: collect}
	for _, r := range rules {
		if p.skips(r.kind) {
			continue
		}
		r.run(p)
	}
	return Result{
		HTML:       p.fillDeferred(fillSpaces(tidy(p.render()))),
		Includes:   unique(p.included),
		Links:      unique(p.linkedPages),
		Code:       p.codeBlocks,
		HTMLBlocks: p.htmlBlocks,
	}
}

// recordedBlock writes itself into the parser's results (Result.Code etc.)
// at render time. That way blocks a later rule threw out, like a false
// [[iftags]], never show up there.
type recordedBlock struct {
	blockToken
	record func(p *parser)
}

func (r recordedBlock) html(p *parser) string {
	r.record(p)
	return r.blockToken.html(p)
}

func (p *parser) skips(k ruleKind) bool {
	switch p.opts.Context {
	case MessageContext:
		return k == pageSyntax || k == pageBlock
	case InlineContext:
		return k != always
	}
	return false
}

// localFileOff is true when an attached file ("page/file" or bare "file")
// isn't allowed here. Messages need Page.FullName for bare names.
func (p *parser) localFileOff(name string) bool {
	switch p.opts.Context {
	case MessageContext:
		return p.opts.Page.FullName == "" && !strings.Contains(name, "/")
	case InlineContext:
		return true
	}
	return false
}

func unique(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

var whitespace = regexp.MustCompile(`[ \t\n\r\f]+`)

// these end a line in Text(), other blocks get a blank line
var lineTags = map[string]bool{"br": true, "li": true, "tr": true, "dt": true, "dd": true, "td": true, "th": true}

// Text renders the page as plain text for search. Whitespace collapses,
// br/li/tr break the line and other blocks get a blank line around them.
// Scripts, styles, iframes and math source are skipped.
func (o Options) Text(source string) string {
	z := html.NewTokenizer(strings.NewReader(o.Render(source)))
	var b strings.Builder
	skip := 0   // inside <script> or <style>
	inMath := 0 // inside <math>, everything in there is inline
	breakLine := func(n int) {
		s := b.String()
		trimmed := strings.TrimRight(s, " ")
		have := len(trimmed) - len(strings.TrimRight(trimmed, "\n"))
		if len(strings.TrimSpace(trimmed)) == 0 {
			return
		}
		b.Reset()
		b.WriteString(trimmed)
		for ; have < n; have++ {
			b.WriteString("\n")
		}
	}
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		t := z.Token()
		switch tt {
		case html.TextToken:
			if skip > 0 {
				continue
			}
			// one space, none at line start or after a space
			text := whitespace.ReplaceAllString(t.Data, " ")
			if s := b.String(); s == "" || strings.HasSuffix(s, "\n") || strings.HasSuffix(s, " ") {
				text = strings.TrimLeft(text, " ")
			}
			b.WriteString(text)
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			switch {
			case t.Data == "math":
				if tt == html.StartTagToken {
					inMath++
				} else if tt == html.EndTagToken && inMath > 0 {
					inMath--
				}
			case inMath > 0 && !mathText(t.Data):
			case t.Data == "script" || t.Data == "style" || mathText(t.Data):
				if tt == html.StartTagToken {
					skip++
				} else if tt == html.EndTagToken && skip > 0 {
					skip--
				}
			case lineTags[t.Data]:
				if t.Data == "br" || tt != html.EndTagToken {
					breakLine(1)
				}
			case !inlineTags[t.Data] && !voidTags[t.Data]:
				breakLine(2)
			}
		}
	}
	return strings.TrimSpace(b.String())
}
