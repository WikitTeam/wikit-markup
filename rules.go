package wikitm

import "strings"

type rule func(p *parser)

// The order IS the grammar. Each rule only sees what the earlier ones left.
var rules = []rule{
	cleanSourceRule,
	escapeMarkersRule,
	brRule,
	paragraphRule,
	colorRule,
	strongRule,
	emphasisRule,
	underlineRule,
	strikethroughRule,
	monoRule,
	superscriptRule,
	subscriptRule,
	dropNewlinesRule,
}

// Source text that already contains our marker char, escape it
func escapeMarkersRule(p *parser) {
	if !strings.ContainsRune(p.src, tokenMark) {
		return
	}
	var b strings.Builder
	for _, r := range p.src {
		switch r {
		case tokenMark:
			b.WriteString(p.addToken(literal(string(tokenMark))))
		default:
			b.WriteRune(r)
		}
	}
	p.src = b.String()
}
