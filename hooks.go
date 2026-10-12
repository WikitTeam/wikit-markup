package wikitm

import "strings"

// [data-wikitm="toc-fold"] etc. so themes and JS don't have to match on
// onclick strings. Our own thing, Wikidot has nothing like it.
//
// footnote-ref footnote-back bibcite equation-ref toc-fold toc-unfold
// collapsible-unfold collapsible-fold tab
const hookKey = "data-wikitm"

func dataAttr(hook string) string {
	return " " + hookKey + `="` + hook + `"`
}

// authors can't set these, [[div data-wikitm="tab"]] would act like a tab
func reservedAttr(key string) bool {
	return strings.HasPrefix(key, hookKey)
}
