package wikitm

import (
	"strconv"
	"strings"
)

// Placeholders are tokenMark + token number + tokenMark. Can't be a raw byte like
// 0xFF, Go's regexp reads a lone 0xFF as U+FFFD. So a private use char.
// escapeMarkersRule escapes any that are already in the source.
const tokenMark = ''

// A token is something a rule took out of the source. A placeholder sits
// where it was until render puts the HTML back.
type token interface {
	html(p *parser) string
}

type parser struct {
	src    string
	tokens []token
	opts   Options

	headings   int            // headings numbered so far, for their ids
	tocEntries []tocEntry     // the headings that go into a table of contents
	footnotes  []string       // the texts of the footnotes, in order
	tabviews   int            // tab views so far, for their ids
	galleries  int            // galleries so far, for their ids
	bibItems   map[string]int // the number of each bibliography label
	bibcites   int            // citations so far, for their ids

	equationCount int            // [[math]] blocks so far
	equations     map[string]int // the number of each equation label

	// Options.Collect, keep every branch
	collect bool
	// for Result
	included   []string
	codeBlocks []CodeBlock
	htmlBlocks []string

	// placeholder -> what it was in the source, module bodies need it back
	sources map[string]string

	// HTML that skips Tidy (module output etc.), a deferMark stands in for it
	deferred []string

	// so we ask the host once, answer cached in pageTitles
	linkedPages []string
	pageTitles  map[string]string
}

func (p *parser) addToken(t token) string {
	id := len(p.tokens)
	p.tokens = append(p.tokens, t)
	return string(tokenMark) + strconv.Itoa(id) + string(tokenMark)
}

// htmlspecialchars with ENT_COMPAT. ' untouched, &amp; -> &amp;amp;
var escaper = strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;")

// render escapes the text and swaps placeholders for token HTML. Token HTML
// isn't scanned again, a token can't expand into another placeholder.
func (p *parser) render() string {
	var b strings.Builder
	rest := p.src
	for {
		start := strings.IndexRune(rest, tokenMark)
		if start < 0 {
			b.WriteString(escaper.Replace(rest))
			break
		}
		b.WriteString(escaper.Replace(rest[:start]))
		rest = rest[start+len(string(tokenMark)):]
		end := strings.IndexRune(rest, tokenMark)
		if end < 0 {
			// unterminated placeholder eats rest of the text.
			// shouldn't happen, no rule makes one
			break
		}
		id, err := strconv.Atoi(rest[:end])
		if err == nil && id >= 0 && id < len(p.tokens) {
			b.WriteString(p.tokens[id].html(p))
		}
		rest = rest[end+len(string(tokenMark)):]
	}
	return b.String()
}

type literal string

func (l literal) html(*parser) string { return string(l) }
