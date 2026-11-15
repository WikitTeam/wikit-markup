package wikitm

import (
	"regexp"
	"strings"
)

// [[[target#anchor|label]]]. Only the label may contain "|", and nothing
// may contain a placeholder, "[[[a|@@x@@]]]" stays text.
var tripleLinkPattern = regexp.MustCompile(
	`\[\[\[([^\]|\[#` + string(tokenMark) + `]+)` +
		`(?:#([^\]|\[#` + string(tokenMark) + `]*))?` +
		`(?:\|([^\]\[` + string(tokenMark) + `]*))?\]\]\]`)

// what PHP's trim() strips
const phpSpaces = " \t\n\r\x00\x0b"

// URLs instead of page names. Case sensitive, HTTPS://x is a page
var urlPrefixes = []string{"http://", "https://", "ftp://", "gopher://", "news://", "mms://", "mailto:", "/"}

// [[[page|]]] uses the page title as label. Missing pages get "newpage".
// Existence is looked up once for the whole page, not per link.
func pageLinkRule(p *parser) {
	p.replace(tripleLinkPattern, func(m []string) string {
		// was there a # or | at all, even with nothing after it
		rest := m[0][len("[[[")+len(m[1]):]
		hasAnchor := rest[0] == '#'
		if hasAnchor {
			rest = rest[1+len(m[2]):]
		}
		hasLabel := rest[0] == '|'
		return p.addToken(p.tripleLink(m[1], m[2], m[3], hasAnchor, hasLabel))
	})
}

func (p *parser) tripleLink(target, anchor, label string, hasAnchor, hasLabel bool) token {
	// * = new tab, but only for URLs. On a page name it's part of the name
	newTab := false
	if rest, ok := strings.CutPrefix(target, "*"); ok && looksLikeURL(phpTrim(rest)) {
		newTab = true
		target = rest
	}
	target = phpTrim(target)
	label = phpTrim(label)
	fragment := ""
	if hasAnchor {
		fragment = "#" + strings.ReplaceAll(strings.TrimRight(anchor, phpSpaces), " ", "%20")
	}

	if looksLikeURL(target) {
		text := label
		if text == "" {
			text = target
		}
		return addressLink{href: strings.ReplaceAll(target, " ", "%20") + fragment, text: text, newTab: newTab}
	}

	name := p.pageName(target)
	p.linkedPages = append(p.linkedPages, name)
	link := pageLink{name: name, fragment: fragment, text: label}
	switch {
	case !hasLabel:
		// raw name minus category, but "[[[:a]]]" shows ":a"
		link.text = target
		if i := strings.IndexByte(target, ':'); i > 0 {
			link.text = phpTrim(target[i+1:])
		}
	case label == "":
		link.fromTitle = true
	}
	return link
}

func looksLikeURL(s string) bool {
	for _, prefix := range urlPrefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

type addressLink struct {
	href, text string
	newTab     bool
}

func (l addressLink) html(*parser) string {
	return `<a href="` + escaper.Replace(l.href) + `"` + targetAttr(l.newTab) + ">" + escaper.Replace(l.text) + "</a>"
}

type pageLink struct {
	name      string // the page's name in addresses
	fragment  string // "#anchor", or empty
	text      string
	fromTitle bool // show the page's title instead of text
}

func (l pageLink) html(p *parser) string {
	title, exists := p.pageTitle(l.name)
	text := l.text
	if l.fromTitle {
		text = l.name
		if exists && title != "" {
			text = title
		}
	}
	class := ""
	if !exists {
		class = ` class="newpage"`
	}
	return "<a" + class + ` href="/` + escaper.Replace(l.name+l.fragment) + `">` + escaper.Replace(text) + "</a>"
}

func targetAttr(newTab bool) string {
	if newTab {
		return ` target="_blank"`
	}
	return ""
}

// host decides, otherwise unixName (and "_default:" gets dropped)
func (p *parser) pageName(written string) string {
	if p.opts.Pages != nil {
		return p.opts.Pages.PageName(written)
	}
	return strings.TrimPrefix(unixName(written), "_default:")
}

// First call fetches titles for every page linked so far in one go.
func (p *parser) pageTitle(name string) (title string, exists bool) {
	if p.opts.Pages == nil {
		return "", false
	}
	if p.pageTitles == nil {
		var names []string
		seen := make(map[string]bool)
		for _, n := range p.linkedPages {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
		p.pageTitles = p.opts.Pages.PageTitles(names)
		if p.pageTitles == nil {
			p.pageTitles = map[string]string{}
		}
	}
	title, exists = p.pageTitles[name]
	return title, exists
}
