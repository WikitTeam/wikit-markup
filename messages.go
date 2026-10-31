package wikitm

import "strings"

// Messages translates the UI strings we put in pages ("Table of Contents"
// etc.).
type Messages interface {
	// "" means use the default (Wikidot's English). We fill in {name}
	// style placeholders ourselves.
	Message(id string) string
}

// Wikidot's English.
var defaultMessages = map[string]string{
	"bibcite-missing":      "Bibliography item {label} not found.",
	"bibliography-title":   "Bibliography",
	"collapsible-hide":     "– hide block",
	"collapsible-open":     "+ show block",
	"footnote-block-title": "Footnotes",
	"table-of-contents":    "Table of Contents",
	"toc-close":            "fold",
	"toc-open":             "unfold",

	// [[button]], checked on scp-wiki
	"button-edit":          "edit",
	"button-edit-append":   "append",
	"button-edit-sections": "edit sections",
	"button-history":       "history",
	"button-print":         "print",
	"button-files":         "files",
	"button-tags":          "tags",
	"button-source":        "view source",
	"button-backlinks":     "backlinks",
	"button-talk":          "talk",
	"button-delete":        "delete",
	"button-rename":        "rename",
	"button-site-tools":    "site tools",
	"button-edit-meta":     "edit meta",
	"button-watchers":      "watchers",
	"button-parent":        "parent",
	"button-lock-page":     "lock page",
	"button-unknown":       "{type} is not a valid button type",
	"button-tags-text":     "You need to set text for set-tags button.",

	// [[gallery]] with no list
	"gallery-no-page":   "Error selecting page.",
	"gallery-no-images": "Sorry, we couldn't find any images attached to this page.",
}

func (p *parser) msg(id string, args ...string) string {
	text := ""
	if p.opts.Messages != nil {
		text = p.opts.Messages.Message(id)
	}
	if text == "" {
		text = defaultMessages[id]
	}
	for i := 0; i+1 < len(args); i += 2 {
		text = strings.ReplaceAll(text, "{"+args[i]+"}", args[i+1])
	}
	return text
}
