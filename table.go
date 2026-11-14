package wikitm

import (
	"regexp"
	"strconv"
	"strings"
)

// tableRule is the || table. Lines starting with || are rows. Text after
// the last || is thrown away. "||||" means colspan, "|||| x ||" spans two.
// "~ " is a heading cell, "< " "> " "= " align. The space after the marker
// matters, ||~x|| is just text.
func tableRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 1; i < len(s); {
		if s[i-1] != '\n' || !strings.HasPrefix(s[i:], "||") {
			next := strings.IndexByte(s[i:], '\n')
			if next < 0 {
				break
			}
			i += next + 1
			continue
		}
		end := tableEnd(s, i)
		if end < 0 {
			break
		}
		b.WriteString(s[last : i-1]) // the line breaks around the table are replaced
		b.WriteString("\n")
		b.WriteString(p.tableTokens(s[i:end]))
		b.WriteString("\n\n")
		last = end + 1
		i = last
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

func tableEnd(s string, start int) int {
	for i := start; ; {
		nl := strings.IndexByte(s[i:], '\n')
		if nl < 0 {
			return -1
		}
		nl += i
		if !strings.HasPrefix(s[nl+1:], "||") {
			return nl
		}
		i = nl + 1
	}
}

var cellMarks = map[string]string{
	"< ": ` style="text-align: left;"`,
	"> ": ` style="text-align: right;"`,
	"= ": ` style="text-align: center;"`,
}

func (p *parser) tableTokens(rows string) string {
	var b strings.Builder
	b.WriteString(p.addToken(blockHTML(`<table class="wiki-content-table">`)))
	for _, row := range strings.Split(rows, "\n") {
		b.WriteString(p.addToken(blockHTML("<tr>")))
		cells := strings.Split(row, "||")
		span := 1
		for _, cell := range cells[1 : len(cells)-1] {
			if cell == "" {
				span++
				continue
			}
			tag, attrs := "td", ""
			if len(cell) >= 2 {
				if cell[:2] == "~ " {
					tag, cell = "th", cell[2:]
				} else if a, ok := cellMarks[cell[:2]]; ok {
					attrs, cell = a, cell[2:]
				}
			}
			if span > 1 {
				attrs = ` colspan="` + strconv.Itoa(span) + `"` + attrs
			}
			b.WriteString(p.addToken(blockHTML("<" + tag + attrs + ">")))
			b.WriteString(phpTrim(cell))
			b.WriteString(p.addToken(blockHTML("</" + tag + ">")))
			span = 1
		}
		b.WriteString(p.addToken(blockHTML("</tr>")))
	}
	b.WriteString(p.addToken(blockHTML("</table>")))
	return b.String()
}

var (
	tableHead   = regexp.MustCompile(`(?i)^\[\[table(\s[^\]]*)?\]\]`)
	rowHead     = regexp.MustCompile(`(?i)^\[\[row(\s[^\]]*)?\]\]`)
	rowEnd      = regexp.MustCompile(`(?i)^\[\[/row\]\]`)
	tableEndTag = regexp.MustCompile(`(?i)^\[\[/table\]\]`)
	cellHead    = regexp.MustCompile(`(?i)^\[\[(column|col|cell|hcell)(\s[^\]]*)?\]\]`)
	cellEnd     = regexp.MustCompile(`(?i)^\[\[/(?:column|col|cell|hcell)\]\]`)
)

// blockTableRule is [[table]] / [[row]] / [[cell]]. Strict. Anything but
// rows in a table or cells in a row (old [[column]] and [[col]] count) and
// the whole thing stays text.
//
// A cell with a blank line inside gets paragraphs, otherwise it's trimmed.
func blockTableRule(p *parser) {
	s := p.src
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		k := strings.Index(s[i:], "[[")
		if k < 0 {
			break
		}
		i += k
		t, ok := parseBlockTable(s, i)
		if !ok {
			i += 2
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString("\n\n" + p.blockTableTokens(s, t) + "\n\n")
		last = t.end
		i = t.end
	}
	b.WriteString(s[last:])
	p.src = b.String()
}

type blockTable struct {
	attrs      string
	rows       []blockRow
	start, end int // the whole block, s[start:end]
}

type blockRow struct {
	attrs string
	cells []blockCell
}

type blockCell struct {
	head       bool // [[hcell]]
	attrs      string
	start, end int // the body, s[start:end]
	tables     []blockTable
}

func parseBlockTable(s string, i int) (blockTable, bool) {
	t := blockTable{start: i}
	m := tableHead.FindStringSubmatch(s[i:])
	if m == nil {
		return t, false
	}
	t.attrs = m[1]
	i += len(m[0])
	for {
		i = skipSpace(s, i)
		if loc := tableEndTag.FindStringIndex(s[i:]); loc != nil {
			if len(t.rows) == 0 {
				return t, false
			}
			t.end = i + loc[1]
			return t, true
		}
		row, next, ok := parseBlockRow(s, i)
		if !ok {
			return t, false
		}
		t.rows = append(t.rows, row)
		i = next
	}
}

func parseBlockRow(s string, i int) (blockRow, int, bool) {
	var r blockRow
	m := rowHead.FindStringSubmatch(s[i:])
	if m == nil {
		return r, 0, false
	}
	r.attrs = m[1]
	i += len(m[0])
	for {
		i = skipSpace(s, i)
		if loc := rowEnd.FindStringIndex(s[i:]); loc != nil {
			if len(r.cells) == 0 {
				return r, 0, false
			}
			return r, i + loc[1], true
		}
		cell, next, ok := parseBlockCell(s, i)
		if !ok {
			return r, 0, false
		}
		r.cells = append(r.cells, cell)
		i = next
	}
}

// first cell end tag that isn't inside a nested table
func parseBlockCell(s string, i int) (blockCell, int, bool) {
	var c blockCell
	m := cellHead.FindStringSubmatch(s[i:])
	if m == nil {
		return c, 0, false
	}
	c.head = strings.EqualFold(m[1], "hcell")
	c.attrs = m[2]
	c.start = i + len(m[0])
	for j := c.start; j < len(s); {
		k := strings.Index(s[j:], "[[")
		if k < 0 {
			break
		}
		j += k
		if loc := cellEnd.FindStringIndex(s[j:]); loc != nil {
			c.end = j
			return c, j + loc[1], true
		}
		if t, ok := parseBlockTable(s, j); ok {
			c.tables = append(c.tables, t)
			j = t.end
			continue
		}
		j += 2
	}
	return c, 0, false
}

func skipSpace(s string, i int) int {
	for i < len(s) && isPHPSpace(s[i]) {
		i++
	}
	return i
}

func (p *parser) blockTableTokens(s string, t blockTable) string {
	var b strings.Builder
	b.WriteString(p.addToken(blockHTML("<table" + attrString(parseAttrs("table", t.attrs)) + ">")))
	for _, r := range t.rows {
		b.WriteString(p.addToken(blockHTML("<tr" + attrString(parseAttrs("tr", r.attrs)) + ">")))
		for _, c := range r.cells {
			tag := "td"
			if c.head {
				tag = "th"
			}
			b.WriteString(p.addToken(blockHTML("<" + tag + attrString(parseAttrs(tag, c.attrs)) + ">")))
			body := p.cellBody(s, c)
			if strings.Contains(body, "\n\n") {
				body = "\n\n" + body + "\n\n"
			} else {
				body = phpTrim(body)
			}
			b.WriteString(body)
			b.WriteString(p.addToken(blockHTML("</" + tag + ">")))
		}
		b.WriteString(p.addToken(blockHTML("</tr>")))
	}
	b.WriteString(p.addToken(blockHTML("</table>")))
	return b.String()
}

func (p *parser) cellBody(s string, c blockCell) string {
	var b strings.Builder
	last := c.start
	for _, t := range c.tables {
		b.WriteString(s[last:t.start])
		b.WriteString("\n\n" + p.blockTableTokens(s, t) + "\n\n")
		last = t.end
	}
	b.WriteString(s[last:c.end])
	return b.String()
}
