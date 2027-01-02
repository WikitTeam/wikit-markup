package wikitm

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// [[html]], [[embed]], [[iframe]]. Not what Wikidot does, theirs let a frame
// navigate the page without a click.

// goes in after Tidy
type deferredBlock string

func (d deferredBlock) html(p *parser) string { return p.deferHTML(string(d)) }
func (deferredBlock) block()                  {}

// No allow-top-navigation on purpose, only after a click.
const frameSandbox = "allow-scripts allow-top-navigation-by-user-activation allow-popups allow-modals"

// start tag at line start, end tag followed by whitespace or EOF
var htmlBlock = regexp.MustCompile(`(?ims)^\[\[html(\s[^\]]*)?\]\](.*?)\[\[/html\]\](\s|$)`)

// htmlRule puts [[html]] into its own sandboxed iframe via srcdoc. No
// allow-same-origin there, it can't touch the site. external="true" loads
// it from the file domain instead.
//
// Has to run right after [[code]] to get the raw text. A [[code]] inside is
// a placeholder by then, Wikidot prints that as a number between two U+FFFD
// and we copy it.
func htmlRule(p *parser) {
	n := 0
	p.src = htmlBlock.ReplaceAllStringFunc(p.src, func(m string) string {
		sub := htmlBlock.FindStringSubmatch(m)
		params, after := parseModuleParams(sub[1]), sub[3]
		contents := strings.TrimPrefix(strings.TrimSuffix(sub[2], "\n"), "\n")
		contents = strings.ReplaceAll(contents, string(tokenMark), "�")
		// the frame reports its height under this id, needs to be stable
		// across renders
		id := "wikitm-html-" + fmt.Sprintf("%x", md5.Sum([]byte(fmt.Sprint(n, contents))))[:16]
		n++

		var b strings.Builder
		b.WriteString(`<iframe id="` + id + `"`)
		if strings.EqualFold(params["external"], "true") {
			hash := fmt.Sprintf("%x", md5.Sum([]byte(contents)))
			// No file domain = same host. Can't emit "//" + "" or
			// local--html becomes the hostname. Same host also means
			// allow-same-origin would hand the frame the site's own
			// origin (cookies, the parent page), so it only goes with a
			// file domain. A host that sets MediaDomain to its own domain
			// has to sandbox those responses itself (CSP sandbox).
			src := "/local--html/" + p.opts.Page.FullName + "/" + hash + "-" + id
			sandbox := frameSandbox
			if p.opts.Page.MediaDomain != "" {
				src = "//" + p.opts.Page.MediaDomain + src
				sandbox += " allow-same-origin"
			}
			b.WriteString(` src="` + escaper.Replace(src) + `" sandbox="` + sandbox + `"`)
		} else {
			injected := ""
			if p.opts.HTML != nil {
				injected = p.opts.HTML.InjectedCode(id)
			}
			b.WriteString(` srcdoc="` + escaper.Replace(injected+contents) + `" sandbox="` + frameSandbox + `"`)
		}
		b.WriteString(` allow="fullscreen" allowfullscreen="allowfullscreen" style="width: 100%; height: 0"` +
			` class="html-block-iframe" frameborder="0" allowtransparency="true"></iframe>`)
		ph := p.sourceToken(recordedBlock{deferredBlock(b.String()), func(p *parser) {
			p.htmlBlocks = append(p.htmlBlocks, contents)
		}}, strings.TrimSuffix(m, after))
		return "\n\n" + ph + "\n\n" + after
	})
}

func (p *parser) sourceToken(t token, src string) string {
	ph := p.addToken(t)
	if p.sources == nil {
		p.sources = map[string]string{}
	}
	p.sources[ph] = src
	return ph
}

func (p *parser) restoreSources(s string) string {
	if len(p.sources) == 0 || !strings.ContainsRune(s, tokenMark) {
		return s
	}
	for ph, src := range p.sources {
		s = strings.ReplaceAll(s, ph, src)
	}
	return s
}

var embedBlock = regexp.MustCompile(`(?is)\[\[embed(?:audio|video)?\]\](.*?)\[\[/embed(?:audio|video)?\]\]`)

// embedRule takes an [[embed]] with exactly one <iframe> in it and puts the
// frame straight in the page (themes size these with CSS). http(s) or //
// only, anything else stays text.
func embedRule(p *parser) {
	p.src = embedBlock.ReplaceAllStringFunc(p.src, func(m string) string {
		src, attrs, ok := singleIframe(embedBlock.FindStringSubmatch(m)[1])
		if !ok || !embeddable(src) {
			// as text, line by line, so the URLs don't become links later
			lines := strings.Split(m, "\n")
			for i, line := range lines {
				if line != "" {
					lines[i] = p.addToken(plainText(line))
				}
			}
			return strings.Join(lines, "\n")
		}
		return "\n\n" + p.addToken(deferredBlock(frame(src, attrs))) + "\n\n"
	})
}

// singleIframe: one <iframe>, end tag optional, only whitespace around.
func singleIframe(code string) (src string, attrs []attr, ok bool) {
	z := html.NewTokenizer(strings.NewReader(code))
	seenStart, seenEnd := false, false
	var raw strings.Builder
	for {
		tt := z.Next()
		switch {
		case tt == html.ErrorToken:
			return src, parseAttrs("iframe", raw.String()), seenStart
		case tt == html.TextToken:
			if strings.TrimSpace(string(z.Text())) != "" {
				return "", nil, false
			}
		case (tt == html.StartTagToken || tt == html.SelfClosingTagToken) && !seenStart:
			t := z.Token()
			if t.Data != "iframe" {
				return "", nil, false
			}
			seenStart = true
			for _, a := range t.Attr {
				if a.Key == "src" {
					src = a.Val
					continue
				}
				raw.WriteString(" " + a.Key + `="` + strings.ReplaceAll(a.Val, `"`, `\"`) + `"`)
			}
		case tt == html.EndTagToken && seenStart && !seenEnd:
			if z.Token().Data != "iframe" {
				return "", nil, false
			}
			seenEnd = true
		default:
			return "", nil, false
		}
	}
}

// this frame runs as part of the page, plain web URLs only
func embeddable(src string) bool {
	return webURL(src)
}

// http(s) or // in front, after the browser's cleanup
func webURL(u string) bool {
	s := browserURL(u)
	for _, prefix := range []string{"https://", "http://", "//"} {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

var iframeBlock = regexp.MustCompile(`(?i)\[\[iframe\s+(\S+)([^\]]*)\]\]`)

// [[iframe url attrs]]. URL checked like a link's (no javascript:/data:)
func iframeRule(p *parser) {
	p.src = iframeBlock.ReplaceAllStringFunc(p.src, func(m string) string {
		sub := iframeBlock.FindStringSubmatch(m)
		if !safeHref(sub[1]) {
			return m
		}
		return "\n\n" + p.addToken(deferredBlock(frame(sub[1], parseAttrs("iframe", sub[2])))) + "\n\n"
	})
}

// A relative src is this site, maybe an uploaded .html. No
// allow-same-origin for those or it runs as the site.
func frame(src string, attrs []attr) string {
	sandbox := frameSandbox
	if webURL(src) {
		sandbox += " allow-same-origin"
	}
	return `<iframe src="` + escaper.Replace(src) + `" sandbox="` + sandbox + `"` +
		` allowfullscreen="" crossorigin=""` + attrString(attrs) + `></iframe>`
}

func safeHref(url string) bool {
	lower := browserURL(url)
	switch {
	case strings.HasPrefix(url, ":"):
		return false
	case lower == "javascript:;":
		return true
	case scriptURL(lower):
		return false
	}
	return true
}

// browserURL is the URL the way a browser reads it. Control chars and
// spaces at the ends go, tabs and newlines go everywhere, so
// "\x01javascript:" is still javascript:. TrimSpace isn't enough.
func browserURL(u string) string {
	u = strings.TrimFunc(u, func(r rune) bool { return r <= ' ' })
	u = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, u)
	return strings.ToLower(u)
}

func scriptURL(lower string) bool {
	for _, s := range []string{"javascript:", "vbscript:", "data:"} {
		if strings.HasPrefix(lower, s) {
			return true
		}
	}
	return false
}
