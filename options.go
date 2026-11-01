package wikitm

// Options is everything rendering needs from the site around the page:
// modules, which pages exist, includes etc. Any field can be nil, then we
// act like a site that knows nothing.
//
// None of the interface methods can fail. If the host can't answer it
// returns the zero value.
type Options struct {
	// Context defaults to a normal page.
	Context Context
	Pages   Pages
	// Messages has the UI strings ("Table of Contents" and so on) in the
	// site's language.
	Messages Messages
	Includes Includes
	// IncludeDepth caps nested include rounds. 0 = 10, what a saved
	// Wikidot page does.
	IncludeDepth int
	// IncludeLimit caps how big (bytes) the source can get from includes.
	// The include that would go over, and all after it, stay as text.
	// 0 = 30 MB.
	IncludeLimit int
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

// Includes fetches the pages [[include]] pulls in.
//
// Names are trimmed and that's it. Case, categories, ":site:" prefixes and
// whether a page can be included at all are the host's problem.
type Includes interface {
	// IncludeSources returns name -> source. Leave a name out if it can't
	// be included.
	IncludeSources(names []string) map[string]string
	// IncludeError is the markup shown instead of an include that failed,
	// like a "page doesn't exist" box. Gets parsed with the rest of the page.
	IncludeError(name string) string
}
