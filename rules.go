package wikitm

import "strings"

type rule func(p *parser)

// The order IS the grammar. Each rule only sees what the earlier ones left.
var rules = []rule{
	includeRule,
	noincludeRule,
	cleanSourceRule,
	escapeMarkersRule,
	rawEntitiesRule,
	rawRule,
	backquoteRawRule,
	commentRule,
	joinLinesRule,
	pageLinkRule,
	divGapRule,
	headingRule,
	hrRule,
	splitLineRule,
	clearLineRule,
	lineBreakRule,
	spanRule,
	sizeRule,
	anchorBlockRule,
	divRule,
	alignRule,
	brRule,
	paragraphRule,
	urlRule,
	emailRule,
	interwikiRule,
	colorRule,
	strongRule,
	emphasisRule,
	underlineRule,
	strikethroughRule,
	monoRule,
	superscriptRule,
	subscriptRule,
	typographyRule,
	dropNewlinesRule,
}

// Source text that already contains our marker chars. tokenMark gets escaped,
// spaceMark just becomes U+FFFD.
func escapeMarkersRule(p *parser) {
	if !strings.ContainsRune(p.src, tokenMark) && !strings.ContainsRune(p.src, spaceMark) {
		return
	}
	var b strings.Builder
	for _, r := range p.src {
		switch r {
		case tokenMark:
			b.WriteString(p.addToken(literal(string(tokenMark))))
		case spaceMark:
			b.WriteRune('�')
		default:
			b.WriteRune(r)
		}
	}
	p.src = b.String()
}
