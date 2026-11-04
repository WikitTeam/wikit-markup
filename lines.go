package wikitm

import (
	"regexp"
	"strconv"
)

// fixed block HTML like <hr />
type blockHTML string

func (b blockHTML) html(*parser) string { return string(b) }
func (blockHTML) block()                {}

// id is "" for "++* text" headings, those stay out of the TOC
type headingStart struct {
	level int
	id    string
}

func (h headingStart) html(*parser) string {
	tag := "h" + strconv.Itoa(h.level)
	if h.id == "" {
		return "\n<" + tag + "><span>"
	}
	return "\n<" + tag + ` id="` + h.id + `"><span>`
}

func (headingStart) block() {}

type headingEnd int

func (h headingEnd) html(*parser) string {
	return "</span></h" + strconv.Itoa(int(h)) + ">\n"
}

func (headingEnd) block() {}

var (
	// "+*" = not in the TOC
	heading       = regexp.MustCompile(`(?m)^(\+{1,6})(\*?) (.*)`)
	hrLine        = regexp.MustCompile(`(?m)^-{4,}$`)
	separator     = regexp.MustCompile(`(?m)^={4,}$`)
	clearLine     = regexp.MustCompile(`(?m)^~{4,}(>|<)?$`)
	lineBreakMark = regexp.MustCompile(` _\n`)
)

// TOC headings get ids toc0, toc1, ...
func headingRule(p *parser) {
	p.replace(heading, func(m []string) string {
		level := len(m[1])
		start := headingStart{level: level}
		if m[2] == "" {
			start.id = "toc" + strconv.Itoa(p.headings)
			p.headings++
			p.tocEntries = append(p.tocEntries, tocEntry{level: level, id: start.id, text: m[3]})
		}
		return "\n" + p.addToken(start) + m[3] + p.addToken(headingEnd(level)) + "\n\n"
	})
}

// 4+ dashes. The docs say 3, they're wrong
func hrRule(p *parser) {
	p.replace(hrLine, func([]string) string {
		return "\n" + p.addToken(blockHTML("<hr />\n")) + "\n\n"
	})
}

// ==== line. Hidden, in a _template page it splits off the notes.
func splitLineRule(p *parser) {
	p.replace(separator, func([]string) string {
		return "\n" + p.addToken(blockHTML(`<div class="content-separator" style="display: none:"></div>`+"\n")) + "\n\n"
	})
}

// ~~~~, ~~~~< and ~~~~>
func clearLineRule(p *parser) {
	p.replace(clearLine, func(m []string) string {
		side := "both"
		switch m[1] {
		case "<":
			side = "left"
		case ">":
			side = "right"
		}
		div := `<div style="clear:` + side + `; height: 0px; font-size: 1px"></div>` + "\n"
		return "\n\n" + p.addToken(blockHTML(div)) + "\n\n"
	})
}

// " _" at the end of a line. <br /> and joins the next line, that's how
// list items and table cells go multi-line.
func lineBreakRule(p *parser) {
	p.replace(lineBreakMark, func([]string) string {
		return p.addToken(lineBreak)
	})
}
