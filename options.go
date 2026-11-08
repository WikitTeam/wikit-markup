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
	Modules Modules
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
	// 0 = 8 MB.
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

// Modules renders [[module]] blocks. We only find the blocks, which
// modules exist and what they do is up to the host.
type Modules interface {
	// RenderModule gets the key="value" params and the body (if the module
	// takes one). The HTML goes into the page untouched, after everything
	// else ran.
	RenderModule(name string, params map[string]string, body string) string
	// does the module have a body closed by [[/module]]
	ModuleHasBody(name string) bool
	// inline modules stay inside the surrounding paragraph
	ModuleIsInline(name string) bool
}
