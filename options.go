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
	Page    Page
	Modules Modules
	// HTML injects extra code into [[html]] frames.
	HTML  HTMLBlocks
	Pages Pages
	Users Users
	// Messages has the UI strings ("Table of Contents" and so on) in the
	// site's language.
	Messages Messages
	Includes Includes
	// Files is for [[gallery]] without a list.
	Files Files
	// IncludeDepth caps nested include rounds. 0 = 10, what a saved
	// Wikidot page does.
	IncludeDepth int
	// IncludeLimit caps how big (bytes) the source can get from includes.
	// The include that would go over, and all after it, stay as text.
	// 0 = 8 MB.
	IncludeLimit int
}

// Page is the page being rendered.
type Page struct {
	// "category:name", or just "name" in _default
	FullName string
	// MediaDomain serves the page's files, e.g. the documents behind
	// [[html external="true"]]. Empty means same host, plain /local--html/... paths,
	// and those frames lose allow-same-origin. Don't set it to the site's own
	// domain unless those responses get a CSP sandbox.
	MediaDomain string
	// false for a page that isn't saved yet, [[iftags]] shows nothing then
	Exists bool
	Tags   []string
}

// HTMLBlocks lets the host add its own code to [[html]] frames.
type HTMLBlocks interface {
	// InjectedCode goes in front of the frame's content, e.g. a script
	// that resizes the frame.
	InjectedCode(id string) string
}

// Files is about attachments.
type Files interface {
	// Images returns the image attachments of the page being rendered,
	// sorted by name like Wikidot's file list (that's the order a
	// [[gallery]] without a list uses). Only called if Page.Exists.
	Images(page string) []string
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
