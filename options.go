package wikitm

// Options is everything rendering needs from the site around the page:
// modules, which pages exist, includes etc. Any field can be nil, then we
// act like a site that knows nothing.
//
// None of the interface methods can fail. If the host can't answer it
// returns the zero value.
type Options struct {
}
