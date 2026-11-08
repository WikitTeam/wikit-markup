package wikitm

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Wikidot pipes every page through HTML Tidy at the very end. A lot of what
// looks like Wikidot behavior is actually Tidy, e.g. in **a //b** c// the
// italics get closed and reopened around </strong>. This mimics libtidy.

type node struct {
	tag      string // "" for text
	attrs    []html.Attribute
	text     string // unescaped text, for text nodes
	children []*node
	parent   *node
	// same-name element inside already ended, don't reopen this one anymore
	noCarry bool
}

// Tidy closes and reopens these around a misplaced end tag.
// Anything not in here counts as a block.
var inlineTags = map[string]bool{
	"a": true, "abbr": true, "b": true, "big": true, "cite": true, "code": true,
	"del": true, "em": true, "font": true, "i": true, "ins": true, "kbd": true,
	"mark": true, "q": true, "s": true, "samp": true, "small": true,
	"span": true, "strike": true, "strong": true, "sub": true, "sup": true,
	"tt": true, "u": true, "var": true,
}

var voidTags = map[string]bool{
	"br": true, "hr": true, "img": true, "input": true, "col": true,
	"area": true, "base": true, "link": true, "meta": true, "wbr": true,
	"embed": true, "param": true, "source": true, "track": true,
}

// never pruned, even empty
var keepEmpty = map[string]bool{
	"td": true, "th": true, "tr": true, "dd": true, "iframe": true,
	"textarea": true, "script": true, "style": true, "object": true,
}

// whitespace in here is content, don't touch it
var rawContent = map[string]bool{
	"pre": true, "textarea": true, "script": true, "style": true,
}

func tidy(s string) string {
	root := buildTree(s)
	fixLists(root)
	flattenMarked(root)
	clean(root)
	var b strings.Builder
	for _, c := range root.children {
		writeNode(&b, c)
	}
	return b.String()
}

type treeBuilder struct {
	root *node
	open []*node // open elements, root first
	// Inline elements a misplaced end tag closed early. Tidy reopens them
	// right before the next bit of content.
	pending []*node
	// Last <p> cut short by a block, and that block. If the p's own </p>
	// shows up while the block is still open, the p gets unwrapped.
	cutPara, cutBy *node
}

func buildTree(s string) *node {
	tb := &treeBuilder{root: &node{}}
	tb.open = []*node{tb.root}
	z := html.NewTokenizer(strings.NewReader(s))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		t := z.Token()
		switch tt {
		case html.TextToken:
			tb.text(t.Data)
		case html.StartTagToken, html.SelfClosingTagToken:
			tb.start(t)
		case html.EndTagToken:
			tb.end(t.Data)
		}
	}
	return tb.root
}

func (tb *treeBuilder) current() *node { return tb.open[len(tb.open)-1] }

func (tb *treeBuilder) appendChild(n *node) {
	parent := tb.current()
	n.parent = parent
	parent.children = append(parent.children, n)
}

func (tb *treeBuilder) reopen() {
	pending := tb.pending
	tb.pending = nil
	for _, p := range pending {
		n := &node{tag: p.tag, attrs: p.attrs}
		tb.appendChild(n)
		tb.open = append(tb.open, n)
	}
}

func (tb *treeBuilder) text(s string) {
	if strings.TrimSpace(s) != "" {
		tb.reopen()
	}
	tb.appendChild(&node{text: s})
}

func (tb *treeBuilder) start(t html.Token) {
	if t.Data == "a" && tb.isOpen("a") && !tb.inMarked() {
		// no nested links. Close the open one, unless we're inside
		// something that becomes plain text anyway
		tb.end("a")
	}
	n := &node{tag: t.Data, attrs: t.Attr}
	if inlineTags[t.Data] || voidTags[t.Data] {
		tb.reopen()
	} else if tb.inParagraph() {
		// Block inside a <p>. Close the p now, its </p> gets dropped later.
		para := tb.openParagraph()
		tb.end("p")
		switch {
		case t.Data == "p":
		case endsWithBreak(para) && t.Data == "div":
			// stays a paragraph before a div ("x<br>" then [[=]] -> <p>x<br></p>)
		case endsWithBreak(para):
			// Ends on a <br>. Tidy unwraps these, "a<br>" before a table
			// stays bare text
			unwrap(para)
		default:
			tb.cutPara, tb.cutBy = para, n
		}
	} else {
		tb.endInline()
	}
	tb.appendChild(n)
	if !voidTags[t.Data] && t.Type != html.SelfClosingTagToken {
		tb.open = append(tb.open, n)
	}
	if t.Data == "div" {
		// Pending inlines get reopened right away at a div start. If a
		// paragraph follows, endInline closes them again and a link ends up
		// empty. "[[a]]⏎[[div]]⏎x⏎[[/div]]⏎[[/a]]" gives <div><a></a><p>x</p></div>.
		tb.reopen()
	}
}

// endInline closes inline elements left open outside a paragraph when a
// block starts. They come back before the next content. Except an <a>
// and anything inside it, those are gone.
func (tb *treeBuilder) endInline() {
	i := len(tb.open)
	for i > 1 && inlineTags[tb.open[i-1].tag] {
		i--
	}
	if i == len(tb.open) {
		return
	}
	var inner []*node
	for _, n := range tb.open[i:] {
		if n.tag == "a" {
			break
		}
		if !n.noCarry {
			inner = append(inner, n)
		}
	}
	tb.open = tb.open[:i]
	tb.pending = append(inner, tb.pending...)
}

func (tb *treeBuilder) openParagraph() *node {
	for i := len(tb.open) - 1; i > 0; i-- {
		if tb.open[i].tag == "p" {
			return tb.open[i]
		}
	}
	return nil
}

func endsWithBreak(n *node) bool {
	for i := len(n.children) - 1; i >= 0; i-- {
		c := n.children[i]
		if c.tag == "" && strings.TrimSpace(c.text) == "" {
			continue
		}
		return c.tag == "br"
	}
	return false
}

func unwrap(n *node) {
	parent := n.parent
	var kids []*node
	for _, c := range parent.children {
		if c != n {
			kids = append(kids, c)
			continue
		}
		for _, g := range n.children {
			g.parent = parent
			kids = append(kids, g)
		}
	}
	parent.children = kids
}

func (tb *treeBuilder) inMarked() bool {
	for _, n := range tb.open {
		for _, a := range n.attrs {
			if a.Key == plainTextMark {
				return true
			}
		}
	}
	return false
}

func (tb *treeBuilder) isOpenNode(n *node) bool {
	for _, o := range tb.open {
		if o == n {
			return true
		}
	}
	return false
}

func (tb *treeBuilder) isOpen(tag string) bool {
	for _, n := range tb.open[1:] {
		if n.tag == tag {
			return true
		}
	}
	return false
}

// true if there's an open <p> and only inline stuff above it
func (tb *treeBuilder) inParagraph() bool {
	for i := len(tb.open) - 1; i > 0; i-- {
		switch tag := tb.open[i].tag; {
		case tag == "p":
			return true
		case !inlineTags[tag]:
			return false
		}
	}
	return false
}

// end tags that can't close past these (</li> stops at a list etc.)
var endScope = map[string]map[string]bool{
	"li": {"ul": true, "ol": true},
	"dt": {"dl": true},
	"dd": {"dl": true},
	"td": {"table": true, "tr": true},
	"th": {"table": true, "tr": true},
	"tr": {"table": true},
}

// inline elements inside these die with them
var keepsInline = map[string]bool{
	"a": true, "td": true, "th": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
}

func (tb *treeBuilder) end(tag string) {
	i := len(tb.open) - 1
	for i > 0 && tb.open[i].tag != tag {
		if endScope[tag][tb.open[i].tag] {
			i = 0
			break
		}
		i--
	}
	if i == 0 {
		// Nothing open by that name, maybe it closes a pending one
		for j := len(tb.pending) - 1; j >= 0; j-- {
			if tb.pending[j].tag == tag {
				tb.pending = append(tb.pending[:j], tb.pending[j+1:]...)
				return
			}
		}
		if tag == "p" && tb.cutPara != nil && tb.isOpenNode(tb.cutBy) {
			unwrap(tb.cutPara)
			tb.cutPara, tb.cutBy = nil, nil
		}
		return // stray, drop it
	}
	// Inline elements inside carry over to the next content. Not out of a
	// link, cell or heading though. "[[a]]a **b[[/a]] c**" leaves c plain.
	if inlineTags[tag] {
		// "[[span]]a [[span]]b[[/span]]⏎⏎c[[/span]]" doesn't reopen the
		// outer span around c
		for _, n := range tb.open[1:i] {
			if n.tag == tag {
				n.noCarry = true
			}
		}
	}
	var inner []*node
	kept := true
	for _, n := range tb.open[i:] {
		if kept && n != tb.open[i] && inlineTags[n.tag] && !n.noCarry {
			inner = append(inner, n)
		}
		if keepsInline[n.tag] {
			kept = false
		}
	}
	tb.open = tb.open[:i]
	tb.pending = append(inner, tb.pending...)
}

// fixLists is Tidy's list repair. Everything directly in a ul/ol ends up in
// an li, and an empty <tr> gets a <td>.
//
// A nested list right after an item moves into it. With no item before it,
// it gets a new li styled "list-style: none; display: inline". Anything
// else goes into the previous item, or a new "list-style: none" one.
// Paragraphs inside an item get unwrapped too.
func fixLists(n *node) {
	for _, c := range n.children {
		if c.tag != "" {
			fixLists(c)
		}
	}
	if n.tag == "tr" && !hasChild(n, "td", "th") {
		n.children = append(n.children, &node{tag: "td", parent: n})
		return
	}
	if n.tag == "li" {
		unwrapParagraphs(n)
		return
	}
	if n.tag != "ul" && n.tag != "ol" {
		return
	}
	var kept []*node
	var lastItem *node // where stray content goes
	add := func(item, c *node) {
		c.parent = item
		item.children = append(item.children, c)
	}
	newItem := func(style string) *node {
		item := &node{tag: "li", attrs: []html.Attribute{{Key: "style", Val: style}}, parent: n}
		kept = append(kept, item)
		return item
	}
	for _, c := range n.children {
		switch {
		case c.tag == "li":
			kept = append(kept, c)
			lastItem = c
		case c.tag == "" && strings.TrimSpace(c.text) == "":
			kept = append(kept, c)
		case c.tag == "ul" || c.tag == "ol":
			if lastItem == nil {
				lastItem = newItem("list-style: none; display: inline")
			}
			add(lastItem, c)
		default:
			if lastItem == nil {
				lastItem = newItem("list-style: none")
			}
			add(lastItem, c)
		}
	}
	n.children = kept
}

// unwrapParagraphs strips the <p>s inside a list item along with the
// whitespace between them. Two paragraphs a and b end up as "ab".
func unwrapParagraphs(n *node) {
	n.children = mergeText(n.children)
	// blank line in the item = two paragraphs (with or without <p>),
	// nothing stays between them
	for _, c := range n.children {
		if c.tag == "" {
			c.text = paragraphGap.ReplaceAllString(c.text, "")
		}
	}
	if !hasChild(n, "p") {
		n.children = dropEmptyText(n.children)
		return
	}
	var kept []*node
	for i, c := range n.children {
		if c.tag == "p" {
			for _, g := range c.children {
				g.parent = n
				kept = append(kept, g)
			}
			continue
		}
		if c.tag == "" {
			if i+1 < len(n.children) && n.children[i+1].tag == "p" {
				c.text = strings.TrimRight(c.text, spaceChars)
			}
			if i > 0 && n.children[i-1].tag == "p" {
				c.text = strings.TrimLeft(c.text, spaceChars)
			}
		}
		kept = append(kept, c)
	}
	n.children = dropEmptyText(kept)
}

// whitespace with a blank line in it
var paragraphGap = regexp.MustCompile(`[ \t\r\f]*\n[ \t\r\f]*\n[ \t\n\r\f]*`)

// The renderer puts this on elements that have to come out as plain text
// (TOC entries for example). flattenMarked strips it again before output.
const plainTextMark = "data-wikitm-plain"

func flattenMarked(n *node) {
	for i, a := range n.attrs {
		if a.Key == plainTextMark {
			n.attrs = append(n.attrs[:i:i], n.attrs[i+1:]...)
			text := &node{text: textOf(n), parent: n}
			n.children = []*node{text}
			return
		}
	}
	for _, c := range n.children {
		flattenMarked(c)
	}
}

func textOf(n *node) string {
	if n.tag == "" {
		return n.text
	}
	var b strings.Builder
	for _, c := range n.children {
		b.WriteString(textOf(c))
	}
	return b.String()
}

func mergeText(nodes []*node) []*node {
	var out []*node
	for _, c := range nodes {
		if c.tag == "" && len(out) > 0 && out[len(out)-1].tag == "" {
			out[len(out)-1].text += c.text
			continue
		}
		out = append(out, c)
	}
	return out
}

func hasChild(n *node, tags ...string) bool {
	for _, c := range n.children {
		for _, t := range tags {
			if c.tag == t {
				return true
			}
		}
	}
	return false
}

// clean is the whitespace / empty element pass, bottom up. Spaces at the
// edge of an inline element move outside it. At the edge of a block they're
// dropped. Empty elements go away.
//
// <pre> etc. are skipped, otherwise the indent on a code block's first line
// would end up outside its <code>.
func clean(n *node) {
	if rawContent[n.tag] {
		return
	}
	for _, c := range n.children {
		if c.tag != "" {
			clean(c)
		}
	}
	var kept []*node
	for _, c := range n.children {
		if c.tag == "" || !inlineTags[c.tag] {
			if c.tag == "" || !prunable(c) || len(c.children) > 0 {
				kept = append(kept, c)
			}
			continue
		}
		lead, trail := hoistSpace(c)
		if lead != "" {
			kept = append(kept, &node{text: lead, parent: n})
		}
		if len(c.children) > 0 || !prunable(c) {
			kept = append(kept, c)
		}
		if trail != "" {
			kept = append(kept, &node{text: trail, parent: n})
		}
	}
	n.children = kept
	if n.tag != "" && !inlineTags[n.tag] && !rawContent[n.tag] {
		trimEdges(n)
	}
}

// hoistSpace cuts the leading/trailing whitespace off an inline element and
// hands it back, the caller puts it outside.
func hoistSpace(n *node) (lead, trail string) {
	if len(n.children) == 0 {
		return "", ""
	}
	if first := n.children[0]; first.tag == "" {
		trimmed := strings.TrimLeft(first.text, spaceChars)
		lead = first.text[:len(first.text)-len(trimmed)]
		first.text = trimmed
	}
	if last := n.children[len(n.children)-1]; last.tag == "" {
		trimmed := strings.TrimRight(last.text, spaceChars)
		trail = last.text[len(trimmed):]
		last.text = trimmed
	}
	n.children = dropEmptyText(n.children)
	return lead, trail
}

func trimEdges(n *node) {
	if len(n.children) > 0 && n.children[0].tag == "" {
		n.children[0].text = strings.TrimLeft(n.children[0].text, spaceChars)
	}
	if k := len(n.children); k > 0 && n.children[k-1].tag == "" {
		n.children[k-1].text = strings.TrimRight(n.children[k-1].text, spaceChars)
	}
	n.children = dropEmptyText(n.children)
}

const spaceChars = " \t\n\r\f"

func dropEmptyText(nodes []*node) []*node {
	var kept []*node
	for _, c := range nodes {
		if c.tag == "" && c.text == "" {
			continue
		}
		kept = append(kept, c)
	}
	return kept
}

// can Tidy drop n if it's empty?
func prunable(n *node) bool {
	if voidTags[n.tag] || keepEmpty[n.tag] {
		return false
	}
	for _, a := range n.attrs {
		if a.Key == "id" || a.Key == "name" {
			return false
		}
	}
	if len(n.attrs) > 0 && (n.tag == "a" || !inlineTags[n.tag]) {
		return false
	}
	return true
}

// XHTML, same as Tidy's output
func writeNode(b *strings.Builder, n *node) {
	if n.tag == "" {
		b.WriteString(escaper.Replace(n.text))
		return
	}
	b.WriteString("<" + n.tag)
	for _, a := range n.attrs {
		b.WriteString(" " + a.Key + `="` + escaper.Replace(a.Val) + `"`)
	}
	if voidTags[n.tag] {
		b.WriteString(" />")
		return
	}
	b.WriteString(">")
	for _, c := range n.children {
		writeNode(b, c)
	}
	b.WriteString("</" + n.tag + ">")
}
