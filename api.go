package wikitm

// Render turns Wikit Markup into HTML.
//
// Never fails. Garbage in still gives you some HTML back.
func (o Options) Render(source string) string {
	p := &parser{src: source, opts: o}
	for _, r := range rules {
		r(p)
	}
	return fillSpaces(tidy(p.render()))
}

// Render is Options{}.Render, for text with no site around it (no modules,
// no other pages). Never fails either.
func Render(source string) string { return Options{}.Render(source) }
