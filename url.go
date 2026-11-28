package wikitm

import (
	"regexp"
	"strings"
)

const (
	// case sensitive, HTTP://x stays text
	urlScheme = `(?:https?://|ftp://|gopher://|news://|mms://|mailto:)`
	// everything up to the last "/"
	urlPath = `(?:[^ /"'` + string(tokenMark) + `]*/)*`
)

var (
	// Bare URL in text, not preceded by a letter. A * in front means new
	// tab, that's why "**https://x**" turns into "*" + link + "**" on
	// Wikidot. Trailing . or , isn't part of the URL.
	bareURL = regexp.MustCompile(`(^|[^A-Za-z])(\*)?(` + urlScheme + urlPath +
		`[^ \t\n/"'` + string(tokenMark) + `]*[A-Za-z%0-9/?=&~_])`)

	// [url label], url can also be #anchor, /path or javascript:;
	describedURL = regexp.MustCompile(`\[(\*)?(` +
		urlScheme + urlPath + `[^ \t\n/"` + string(tokenMark) + `]*` +
		`|#[a-zA-Z0-9_\-%]*` +
		`|/[^ \t\n"'` + string(tokenMark) + `]*` +
		`|javascript:;` +
		`) ([^\]` + string(tokenMark) + `]+)\]`)
)

// urlRule does [url label] first, then bare URLs.
//
// [# label] and [javascript:; label] are dead links (javascript:;), people
// hang scripts and styles on them. Other javascript: URLs fall through to
// the interwiki rule which shows only the label.
func urlRule(p *parser) {
	p.replace(describedURL, func(m []string) string {
		return p.addToken(urlLink{href: m[2], text: m[3], newTab: m[1] != ""})
	})
	p.replace(bareURL, func(m []string) string {
		return m[1] + p.addToken(urlLink{href: m[3], text: m[3], newTab: m[2] != ""})
	})
}

type urlLink struct {
	href, text string
	newTab     bool
}

func (l urlLink) html(*parser) string {
	href := l.href
	if href == "#" {
		href = "javascript:;"
	}
	return `<a href="` + escaper.Replace(percentEncode(href)) + `"` + targetAttr(l.newTab) + ">" +
		escaper.Replace(l.text) + "</a>"
}

// non-ASCII -> %XX. Only in the href, the label keeps them.
func percentEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x80 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

var (
	emailAddress   = `[_a-z0-9\-]+(?:\.[_a-z0-9\-]+)*@[a-z0-9\-]+(?:\.[a-z0-9\-]+)+`
	describedEmail = regexp.MustCompile(`(?i)\[(` + emailAddress + `) ([^\]\n` + string(tokenMark) + `]+?)\]`)
	bareEmail      = regexp.MustCompile(`(?i)` + emailAddress)
)

func emailRule(p *parser) {
	p.replace(describedEmail, func(m []string) string {
		return p.addToken(emailLink{address: m[1], text: m[2]})
	})
	p.replace(bareEmail, func(m []string) string {
		return p.addToken(emailLink{address: m[0], text: m[0]})
	})
}

// Plain mailto:. We skip Wikidot's reversed-text <span class="wiki-email">
// obfuscation thing.
type emailLink struct{ address, text string }

func (l emailLink) html(*parser) string {
	return `<a href="mailto:` + escaper.Replace(l.address) + `">` + escaper.Replace(l.text) + "</a>"
}

// [site:page label] prefixes Wikidot knows, case insensitive
var interwikiSites = map[string]string{
	"wikipedia":    "https://en.wikipedia.org/wiki/",
	"wikipedia.pl": "https://pl.wikipedia.org/wiki/",
	"pl.wikipedia": "https://pl.wikipedia.org/wiki/",
	"google":       "https://www.google.com/search?q=",
	"dictionary":   "https://dictionary.reference.com/browse/",
}

const (
	interwikiSite = `([A-Za-z0-9_.]+)`
	// no leading ":"
	interwikiPage = `([A-Za-z0-9_/=&~#.;\-+()][A-Za-z0-9_/=&~#.:;\-+()]*)`
)

var (
	interwikiBare      = regexp.MustCompile(`\[` + interwikiSite + `:` + interwikiPage + `\]`)
	interwikiDescribed = regexp.MustCompile(`\[` + interwikiSite + `:` + interwikiPage + ` ([^\]\n` + string(tokenMark) + `]+?)\]`)
)

// interwikiRule handles [site:page] and [site:page label]. Unknown site with
// a label shows just the label, this is also what catches
// [HTTPS://x label] and [javascript:alert(1) label]. Without a label it
// stays text.
func interwikiRule(p *parser) {
	p.replace(interwikiBare, func(m []string) string {
		base, ok := interwikiSites[strings.ToLower(m[1])]
		if !ok {
			return m[0]
		}
		return p.addToken(interwikiLink{href: base + m[2], text: m[2]})
	})
	p.replace(interwikiDescribed, func(m []string) string {
		base, ok := interwikiSites[strings.ToLower(m[1])]
		if !ok {
			return p.addToken(plainText(m[3]))
		}
		return p.addToken(interwikiLink{href: base + m[2], text: m[3]})
	})
}

// Wikidot opens these with an onclick window.open. We keep it because themes
// select on it, and add target="_blank" for no-JS and middle click.
type interwikiLink struct{ href, text string }

func (l interwikiLink) html(*parser) string {
	return `<a href="` + escaper.Replace(l.href) + `" target="_blank" onclick="window.open(this.href, '_blank'); return false;">` +
		escaper.Replace(l.text) + "</a>"
}
