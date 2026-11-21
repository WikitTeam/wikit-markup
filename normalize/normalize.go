// Package normalize canonicalizes HTML for diffing, so two renderings
// compare equal when a browser would show the same thing.
//
// Run both sides through it, Wikidot's HTML and ours.
package normalize

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Whitespace around these doesn't render, drop it. Each one also starts a
// new line in the output, makes diffs much easier to read.
var blockTags = map[string]bool{
	"address": true, "blockquote": true, "body": true, "dd": true, "div": true,
	"dl": true, "dt": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "hr": true, "li": true, "ol": true, "p": true,
	"pre": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "tr": true, "ul": true, "caption": true,
	"colgroup": true, "col": true,
}

// "<br />" and "<br>" both come out as "<br>"
var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"source": true, "track": true, "wbr": true,
}

// Random / hash ids on both sides. Replaced in attributes and in text too,
// tabview ids show up inside a <script>.
var randomIDs = []struct {
	re   *regexp.Regexp
	repl string
}{
	// bibcite-1-11950a
	{regexp.MustCompile(`(bibcite-\d+)-[0-9a-f]+`), "$1-X"},
	// [[html]] iframe src ends in a content hash
	{regexp.MustCompile(`/html/[0-9a-f]+-\d+`), "/html/X"},
	// wiki-tabview-<md5>, and the tabView<md5> JS variable
	{regexp.MustCompile(`(wiki-tabview-|tabView)[0-9a-f]{32}`), "${1}X"},
	// gallery-box-277866
	{regexp.MustCompile(`gallery-box-\d+`), "gallery-box-X"},
	// ours, wikitm-html-1f3870be274f6c49
	{regexp.MustCompile(`wikitm-html-[0-9a-f]+`), "wikitm-html-X"},
	// versioned static path .../v--c5ce02208cf9/...
	{regexp.MustCompile(`/v--[0-9a-f]+/`), "/v--X/"},
}

func unrandom(s string) string {
	for _, r := range randomIDs {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}

var spaces = regexp.MustCompile(`[ \t\r\n\f]+`)

// HTML rewrites HTML into a canonical form.
// This is a tokenizer.
// it does not repair broken HTML, so structural differences
// (such as missing Tidy fixes) stay visble in the comparison
//
// Whitespace collapses (dropped next to blocks and <br>, <pre> untouched).
// Entities are decoded and re-escaped so &#39; == ', nbsp stays "&nbsp;".
// Lowercase names, sorted attributes, random ids masked, comments gone,
// one block element per line.
func HTML(s string) string {
	var toks []html.Token
	z := html.NewTokenizer(strings.NewReader(s))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		if tt == html.CommentToken || tt == html.DoctypeToken {
			continue
		}
		toks = append(toks, z.Token())
	}

	var b strings.Builder
	pre := 0 // depth of open <pre> elements
	for i, t := range toks {
		switch t.Type {
		case html.TextToken:
			if pre > 0 {
				b.WriteString(escapeText(t.Data))
				continue
			}
			text := unrandom(spaces.ReplaceAllString(t.Data, " "))
			if inRawText(toks, i) {
				// not HTML, escaping would just make it unreadable
				b.WriteString(strings.TrimSpace(text))
				continue
			}
			if breaksLine(toks, i-1) {
				text = strings.TrimLeft(text, " ")
			}
			if breaksLine(toks, i+1) {
				text = strings.TrimRight(text, " ")
			}
			b.WriteString(escapeText(text))
		case html.StartTagToken, html.SelfClosingTagToken:
			if blockTags[t.Data] {
				newline(&b)
			}
			writeTag(&b, t)
			if t.Data == "pre" && t.Type == html.StartTagToken {
				pre++
			}
		case html.EndTagToken:
			if voidTags[t.Data] {
				continue
			}
			if t.Data == "pre" && pre > 0 {
				pre--
			}
			b.WriteString("</" + t.Data + ">")
			if blockTags[t.Data] {
				newline(&b)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// &nbsp; stays visible in a diff
func escapeText(s string) string {
	return strings.ReplaceAll(html.EscapeString(s), "\u00a0", "&nbsp;")
}

// block element or <br> at toks[i]? Whitespace next to those doesn't show.
func breaksLine(toks []html.Token, i int) bool {
	if i < 0 || i >= len(toks) {
		return false
	}
	t := toks[i]
	return t.Type != html.TextToken && (blockTags[t.Data] || t.Data == "br")
}

// <script>/<style> content always comes as one text token right after
// the start tag
func inRawText(toks []html.Token, i int) bool {
	if i == 0 {
		return false
	}
	prev := toks[i-1]
	return prev.Type == html.StartTagToken && (prev.Data == "script" || prev.Data == "style")
}

func newline(b *strings.Builder) {
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
}

// onclick handlers from Wikidot's page script, minus the "WIKIDOT." part.
// We emit the same ones on WIKITM., the old renderer emits none. Dropped
// before diffing.
var frontEndCalls = []string{
	"page.utils.scrollToReference(",
	"page.listeners.foldToc(",
	"page.listeners.unfoldToc(",
}

func isFrontEndCall(val string) bool {
	for _, script := range []string{"WIKIDOT.", "WIKITM."} {
		if rest, ok := strings.CutPrefix(val, script); ok {
			return slices.ContainsFunc(frontEndCalls, func(c string) bool { return strings.HasPrefix(rest, c) })
		}
	}
	return false
}

// Wikidot's [[button talk]]. Ours goes through a listener like the rest.
const talkCall = "window.location.href='/talk:'+WIKIREQUEST.info.pageUnixName"

// == target="_blank"
const newWindowCall = "window.open(this.href, '_blank'); return false;"

// frontEndAttrs evens out the script hooks. Drops frontEndCalls and our
// data-wikitm / data-button-type, turns newWindowCall into target="_blank"
// and renames WIKITM. calls to WIKIDOT.
func frontEndAttrs(attrs []html.Attribute) []html.Attribute {
	var out []html.Attribute
	newWindow := false
	for _, a := range attrs {
		if strings.HasPrefix(a.Key, "data-wikitm") || a.Key == "data-button-type" {
			continue
		}
		if a.Key == "onclick" {
			// other calls ([[button]] etc.) stay, names match after the rename
			if a.Val == talkCall {
				a.Val = "WIKIDOT.page.listeners.talkClick(event)"
			}
			if rest, ok := strings.CutPrefix(a.Val, "WIKITM."); ok {
				a.Val = "WIKIDOT." + rest
			}
			if strings.TrimSpace(a.Val) == newWindowCall {
				newWindow = true
				continue
			}
			if isFrontEndCall(a.Val) {
				continue
			}
		}
		out = append(out, a)
	}
	if newWindow && !slices.ContainsFunc(out, func(a html.Attribute) bool { return a.Key == "target" }) {
		out = append(out, html.Attribute{Key: "target", Val: "_blank"})
	}
	return out
}

func writeTag(b *strings.Builder, t html.Token) {
	attrs := frontEndAttrs(t.Attr)
	slices.SortStableFunc(attrs, func(x, y html.Attribute) int {
		return strings.Compare(x.Key, y.Key)
	})
	b.WriteString("<" + t.Data)
	for _, a := range attrs {
		val := unrandom(strings.TrimSpace(spaces.ReplaceAllString(a.Val, " ")))
		b.WriteString(" " + a.Key + `="` + html.EscapeString(val) + `"`)
	}
	b.WriteString(">")
	if voidTags[t.Data] {
		return
	}
	if t.Type == html.SelfClosingTagToken {
		// <div /> isn't valid HTML but it shouldn't look like <div> either
		b.WriteString("</" + t.Data + ">")
	}
}
