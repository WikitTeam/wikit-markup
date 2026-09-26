// Package wikitm renders Wikit Markup (Wikidot-compatible, used by
// ProjectWikit) to HTML.
//
// No syntax tree. A fixed list of rules runs over the source in order, each
// one swaps what it matches for a placeholder, and at the end the
// placeholders turn into HTML. Wikidot's quirks mostly fall out of that order.
//
// Render for a standalone page, Options.Render when there's a site around it.
package wikitm
