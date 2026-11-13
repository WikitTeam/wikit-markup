package wikitm

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	tabviewHead = regexp.MustCompile(`(?i)^\[\[(?:tabview|tabs)(\s[^\]]*)?\]\]`)
	tabviewEnd  = regexp.MustCompile(`(?i)^\[\[/(?:tabview|tabs)\]\] *`)
	tabHead     = regexp.MustCompile(`(?i)^\[\[tab(\s[^\]]*)?\]\]`)
	tabEnd      = regexp.MustCompile(`(?i)\[\[/tab\]\]\n*`)
)

type tab struct {
	title string
	body  string
}

// tabviewRule ([[tabs]] too). Anything but tabs and whitespace inside and
// the whole thing stays text. A tab body ends at the first [[/tab]].
//
// We drop Wikidot's YUI scripts, Script handles switching.
func tabviewRule(p *parser) {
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
		tabs, end, ok := parseTabview(s, i)
		if !ok {
			i++
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString(p.tabviewTokens(tabs, s[i:end]))
		last = end
		i = end
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

func parseTabview(s string, i int) ([]tab, int, bool) {
	m := tabviewHead.FindString(s[i:])
	if m == "" {
		return nil, 0, false
	}
	i += len(m)
	var tabs []tab
	for {
		i = skipSpace(s, i)
		if end := tabviewEnd.FindString(s[i:]); end != "" {
			if len(tabs) == 0 {
				return nil, 0, false
			}
			return tabs, i + len(end), true
		}
		head := tabHead.FindStringSubmatch(s[i:])
		if head == nil {
			return nil, 0, false
		}
		bodyStart := i + len(head[0])
		loc := tabEnd.FindStringIndex(s[bodyStart:])
		if loc == nil {
			return nil, 0, false
		}
		tabs = append(tabs, tab{title: tabTitle(head[1]), body: s[bodyStart : bodyStart+loc[0]]})
		i = bodyStart + loc[1]
	}
}

func tabTitle(args string) string {
	args = strings.TrimSpace(args)
	if t, ok := options(args)["title"]; ok {
		return t
	}
	if rawAttr.MatchString(args) {
		return ""
	}
	return args
}

func (p *parser) tabviewTokens(tabs []tab, source string) string {
	n := p.tabviews
	p.tabviews++
	id := fmt.Sprintf("%x", md5.Sum([]byte(strconv.Itoa(n)+"\x00"+source)))
	var nav strings.Builder
	nav.WriteString(`<div id="wiki-tabview-` + id + `" class="yui-navset"><ul class="yui-nav">`)
	for k, t := range tabs {
		title := t.title
		if title == "" {
			title = "untitled"
		}
		class := ""
		if k == 0 {
			class = ` class="selected"`
		}
		nav.WriteString(`<li` + class + `><a href="javascript:;"` + dataAttr("tab") + `><em>` + escaper.Replace(title) + `</em></a></li>`)
	}
	nav.WriteString(`</ul><div class="yui-content">`)
	var b strings.Builder
	b.WriteString(p.addToken(blockStart(nav.String())) + "\n\n")
	for k, t := range tabs {
		style := ""
		if k > 0 {
			style = ` style="display:none"`
		}
		b.WriteString(p.addToken(blockStart(`<div id="wiki-tab-`+strconv.Itoa(n)+"-"+strconv.Itoa(k)+`"`+style+">")) +
			"\n\n" + t.body + "\n\n" + p.addToken(blockEnd("</div>")))
	}
	b.WriteString("\n\n" + p.addToken(blockEnd("</div></div>")))
	return b.String()
}
