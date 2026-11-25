package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

// [[file]], [[note]], "= " lines, bibliography

var fileTag = regexp.MustCompile(`(?i)\[\[file\s+(.+?)(?:\|(.+?))?\]\]`)

// [[file name|label]], "page/name" for another page's file
func fileRule(p *parser) {
	p.replace(fileTag, func(m []string) string {
		file := phpTrim(m[1])
		label := phpTrim(m[2])
		if label == "" {
			label = file
		}
		if p.localFileOff(file) {
			return m[0]
		}
		page := file
		if !strings.Contains(file, "/") {
			page = p.opts.Page.FullName + "/" + file
		}
		return p.addToken(literal(`<a href="/local--files/` + escaper.Replace(strings.TrimPrefix(page, "/")) + `">` +
			escaper.Replace(label) + "</a>"))
	})
}

var notePattern = &nestedPattern{
	head: regexp.MustCompile(`(?is)^(\n)?\[\[note\]\]\n`),
	end:  endTag("[[/note]]", ""),
}

// start tag has to end its line
func noteRule(p *parser) {
	p.replaceNested(notePattern, func(m *nestedMatch) string {
		open := p.addToken(blockStart(`<div class="wiki-note">`))
		close := p.addToken(blockEnd("</div>"))
		return m.head[1] + m.head[1] + open + "\n\n" + m.body + "\n\n" + close
	})
}

var centerLine = regexp.MustCompile(`(?m)^= (.*)$`)

// "= " line. Each one is its own paragraph, even back to back.
func centerLineRule(p *parser) {
	p.replace(centerLine, func(m []string) string {
		return "\n\n" + p.addToken(blockHTML(`<p style="text-align: center;">`)) + m[1] +
			p.addToken(blockHTML("</p>")) + "\n\n"
	})
}

var (
	bibliographyTag = regexp.MustCompile(`(?sm)^\[\[bibliography(\s+[^\]]+)?\]\](.*?)\[\[/bibliography\]\][ ]*$`)
	bibItem         = regexp.MustCompile(`(?mi)^:\s?([a-z0-9]+)\s?:\s(.*)$`)
	bibciteTag      = regexp.MustCompile(`(?i)\(\(bibcite\s([a-z0-9]+)\)\)`)
)

// only the first [[bibliography]] counts
func bibliographyRule(p *parser) {
	loc := bibliographyTag.FindStringSubmatchIndex(p.src)
	if loc == nil {
		return
	}
	args, inner := "", p.src[loc[4]:loc[5]]
	if loc[2] >= 0 {
		args = p.src[loc[2]:loc[3]]
	}
	title, ok := options(args)["title"]
	if !ok {
		title = p.msg("bibliography-title")
	}
	if p.bibItems == nil {
		p.bibItems = map[string]int{}
	}
	items := bibItem.ReplaceAllStringFunc(inner, func(line string) string {
		g := bibItem.FindStringSubmatch(line)
		n := len(p.bibItems) + 1
		p.bibItems[strings.ToLower(g[1])] = n
		id := strconv.Itoa(n)
		return p.addToken(blockHTML(`<div class="bibitem" id="bibitem-`+id+`">`+id+". ")) +
			phpTrim(g[2]) + p.addToken(blockHTML("</div>"))
	})
	open := `<div class="bibitems">`
	if title != "" {
		open += `<div class="title">` + escaper.Replace(title) + "</div>"
	}
	block := "\n" + p.addToken(blockHTML(open)) + strings.ReplaceAll(items, "\n", " ") + p.addToken(blockHTML("</div>")) + "\n"
	p.src = p.src[:loc[0]] + block + p.src[loc[1]:]
}

// Number is filled in after all rules ran, the cite can come before the
// bibliography.
func bibciteRule(p *parser) {
	p.replace(bibciteTag, func(m []string) string {
		p.bibcites++
		return p.addToken(bibcite{label: m[1], n: p.bibcites})
	})
}

type bibcite struct {
	label string
	n     int // which citation of the page this is
}

func (c bibcite) html(p *parser) string {
	item, ok := p.bibItems[strings.ToLower(c.label)]
	if !ok {
		// escape first, label has markup in it
		text := strings.ReplaceAll(escaper.Replace(p.msg("bibcite-missing")), "{label}",
			"<em>"+escaper.Replace(c.label)+"</em>")
		return `<span class="error-inline">` + text + "</span>"
	}
	id := strconv.Itoa(item)
	return `<a href="javascript:;" class="bibcite" id="bibcite-` + id + "-" + strconv.Itoa(c.n) +
		`" onclick="` + scrollCall("bibitem-"+id) + `"` + dataAttr("bibcite") + `>` + id + "</a>"
}
