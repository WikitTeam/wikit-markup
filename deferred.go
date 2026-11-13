package wikitm

import (
	"strconv"
	"strings"
)

// like tokenMark but for deferred HTML, separate char so they can't collide
const deferMark = ''

// Module output skips Tidy on Wikidot, so we park it until after.
func (p *parser) deferHTML(html string) string {
	id := len(p.deferred)
	p.deferred = append(p.deferred, html)
	return string(deferMark) + strconv.Itoa(id) + string(deferMark)
}

// unknown ids get dropped
func (p *parser) fillDeferred(s string) string {
	if !strings.ContainsRune(s, deferMark) {
		return s
	}
	var b strings.Builder
	parts := strings.Split(s, string(deferMark))
	// text, id, text, id, ...
	for i, part := range parts {
		if i%2 == 0 {
			b.WriteString(part)
			continue
		}
		if id, err := strconv.Atoi(part); err == nil && id >= 0 && id < len(p.deferred) {
			b.WriteString(p.deferred[id])
		}
	}
	return b.String()
}
