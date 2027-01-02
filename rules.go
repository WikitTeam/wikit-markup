package wikitm

import "strings"

type rule func(p *parser)

// which Contexts a rule runs in
type ruleKind int

const (
	always       ruleKind = iota
	pageSyntax            // only on pages: [[include]], [[module]], [[toc]]
	bracketBlock          // not in inline text: the [[...]] blocks
	pageBlock             // [[...]] blocks not in messages either: math
)

type ruleEntry struct {
	run  rule
	kind ruleKind
}

// The order IS the grammar. Each rule only sees what the earlier ones left.
var rules = []ruleEntry{
	{plainSpacesRule, always},
	{includeRule, pageSyntax},
	{noincludeRule, bracketBlock},
	{cleanSourceRule, always},
	{escapeMarkersRule, always},
	{codeRule, bracketBlock},
	// before raw/modules/conditions/comments, it needs the untouched source
	{htmlRule, bracketBlock},
	{rawEntitiesRule, always},
	{rawRule, always},
	{backquoteRawRule, always},
	{moduleRule, pageSyntax},
	// before [[iftags]] on Wikidot, components do stuff like
	// [[iftags [[#ifexpr {$x} == (true) | - ]]]]
	{functionsRule, bracketBlock},
	{iftagsRule, bracketBlock},
	{commentRule, always},
	{iframeRule, bracketBlock},
	{dateRule, bracketBlock},
	{mathRule, pageBlock},
	{joinLinesRule, always},
	{pageLinkRule, always},
	{erefRule, pageBlock},
	{footnoteRule, bracketBlock},
	{footnoteBlockRule, bracketBlock},
	{bibliographyRule, bracketBlock},
	{bibciteRule, always},
	{divGapRule, always},
	{anchorRule, bracketBlock},
	{userRule, bracketBlock},
	{quoteRule, always},
	{headingRule, always},
	{tocRule, pageSyntax},
	{hrRule, always},
	{splitLineRule, always},
	{clearLineRule, always},
	{lineBreakRule, always},
	{spanRule, bracketBlock},
	{sizeRule, bracketBlock},
	{anchorBlockRule, bracketBlock},
	{divRule, bracketBlock},
	{alignRule, bracketBlock},
	{collapsibleRule, bracketBlock},
	{tabviewRule, bracketBlock},
	{noteRule, bracketBlock},
	{galleryRule, pageSyntax},
	{listRule, always},
	{deflistRule, always},
	{tableRule, always},
	{blockTableRule, bracketBlock},
	{buttonRule, pageSyntax},
	{listBlockRule, bracketBlock},
	{imageRule, bracketBlock},
	{embedRule, bracketBlock},
	{fileRule, bracketBlock},
	{centerLineRule, always},
	{brRule, always},
	{paragraphRule, always},
	{urlRule, always},
	{emailRule, always},
	{inlineMathRule, pageBlock},
	{interwikiRule, always},
	{colorRule, always},
	{strongRule, always},
	{emphasisRule, always},
	{underlineRule, always},
	{strikethroughRule, always},
	{monoRule, always},
	{superscriptRule, always},
	{subscriptRule, always},
	{typographyRule, always},
	{dropNewlinesRule, always},
}

// Source text that already contains our marker chars. tokenMark gets escaped,
// deferMark and spaceMark just become U+FFFD.
func escapeMarkersRule(p *parser) {
	if !strings.ContainsRune(p.src, tokenMark) && !strings.ContainsRune(p.src, deferMark) && !strings.ContainsRune(p.src, spaceMark) {
		return
	}
	var b strings.Builder
	for _, r := range p.src {
		switch r {
		case tokenMark:
			b.WriteString(p.sourceToken(literal(string(tokenMark)), string(tokenMark)))
		case deferMark, spaceMark:
			b.WriteRune('�')
		default:
			b.WriteRune(r)
		}
	}
	p.src = b.String()
}
