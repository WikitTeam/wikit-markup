package wikitm

// Options is everything rendering needs from the site around the page:
// modules, which pages exist, includes etc. Any field can be nil, then we
// act like a site that knows nothing.
//
// None of the interface methods can fail. If the host can't answer it
// returns the zero value.
type Options struct {
	Pages Pages
}

// Pages does page name normalization and existence checks for links.
type Pages interface {
	// PageName normalizes a link target to its URL name,
	// "Some Page" -> "some-page", "_default:a" -> "a". The host owns the
	// pages so it decides. With no host we do Wikidot's ASCII rules and
	// strip accents off Latin letters.
	PageName(written string) string
	// PageTitles returns name -> title for the pages that exist. Missing
	// keys mean the page doesn't exist, "" means it exists but has no
	// title. Names come from PageName.
	PageTitles(names []string) map[string]string
}
