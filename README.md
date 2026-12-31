# Wikit Markup

Wikit Markup is a Wikidot-compatible markup renderer written in Go. It is
imported as package `wikitm`, and source files use the `.wikitm` extension.

It is designed to closely reproduce the native Wikidot rendering behavior, including the nonstandard and
malformed markup that many existing pages depend on. Source migrated from
Wikidot works as is and renders nearly identically to the original. Every
input produces HTML.

Try it in your browser at [WikitM Playground](https://wikitm-play.unitreaty.org/).

## Installation

```sh
go get github.com/WikitTeam/wikit-markup
```

## Usage

```go
import wikitm "github.com/WikitTeam/wikit-markup"

html := wikitm.Render("**Hello** //world//")
```

`Render` renders text without any site context. Includes and modules are not
available, and all links are treated as pointing to missing pages. To render
pages of an actual site, set the fields of `Options`:

```go
opts := wikitm.Options{
	Page: wikitm.Page{
		FullName: "scp-173",
		Exists:   true,
		Tags:     []string{"scp", "euclid"},
	},
	Pages:    myPages,    // page name normalization and existence
	Includes: myIncludes, // page sources for [[include]]
	Modules:  myModules,  // rendering of [[module]]
	Users:    myUsers,    // rendering of [[user]]
	Messages: myMessages, // interface strings in the site's language
	Files:    myFiles,    // page attachments, used by [[gallery]]
}

res := opts.RenderAll(source)
// res.HTML                   rendered page
// res.Includes, res.Links    pages the result depends on
// res.Code, res.HTMLBlocks   bodies of [[code]] and [[html]] blocks
```

All fields are optional. A nil field behaves as if the site does not provide
that feature. The interface methods have no error return; when the host
cannot answer, it returns the zero value. The expected behavior of each
method is documented in `options.go`.

The package also provides:

- `Collect`, which treats every condition in `[[#if]]` and related blocks as
  true and keeps all branches. It is intended for indexing the links,
  includes and code blocks a page may produce. The resulting HTML is not
  meant to be displayed.
- `Text`, which returns plain text for search indexing.
- `Context`, which selects the set of allowed syntax: a regular page, a forum
  post (`MessageContext`, without includes, modules or a table of contents),
  or short inline text such as a user profile (`InlineContext`).

## Client script

Footnotes, collapsible blocks, tabs and the table of contents require
`script/wikitm.js`. Load it in `<head>` as a regular (not async) script. It
defines `window.WIKITM` and does not replace functions that are already
defined, so a host can override any of them.

Interactive elements carry a `data-wikitm` attribute (`footnote-ref`,
`collapsible-unfold`, `tab` and others), so themes and scripts can select
them without matching `onclick` values. Page authors cannot set this
attribute.

## Design

The library does not build a syntax tree. Rules are applied to the text in a
fixed order, and each rule replaces its matches with placeholders. A final
pass corrects the resulting HTML. This approach is what allows malformed
input to render as it does on Wikidot. As a consequence, the order of the
rules is significant, and changing the position of one rule usually affects
the output of others.

## HTML normalization

The `normalize` package canonicalizes HTML so that two documents that render
identically in a browser compare as equal. It is useful when comparing output
with HTML from Wikidot.

## Testing

```sh
go test ./...
```

Test cases are in `testdata/cases`, each consisting of a source file and the
expected HTML. A fuzz test is also included:

```sh
go test -fuzz FuzzRender
```

## License

MIT. See [LICENSE](LICENSE).
