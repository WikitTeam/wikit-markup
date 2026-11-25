package wikitm

import (
	"regexp"
	"strings"
)

// Ends at the first ]] even inside quotes. Can span lines.
var buttonTag = regexp.MustCompile(`(?is)\[\[button\s+([a-z0-9_-]+)(\s.*?)?\]\]`)

// onclick per button type. Defined by Script, or by the host's own JS.
var buttonCalls = map[string]string{
	"edit":          "editClick",
	"edit-append":   "append",
	"edit-sections": "toggleEditSections",
	"history":       "historyClick",
	"print":         "printClick",
	"files":         "filesClick",
	"tags":          "editTags",
	"source":        "viewSourceClick",
	"backlinks":     "backlinksClick",
	"talk":          "talkClick",
	"delete":        "deletePage",
	"rename":        "renamePage",
	"site-tools":    "siteTools",
	"edit-meta":     "editMetaClick",
	"watchers":      "watchersClick",
	"parent":        "parentClick",
	"lock-page":     "blockClick",
	"set-tags":      "updateTagsByButton",
}

var (
	// stops at the first non key="value", `foo text="x"` reads nothing
	buttonOption = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)="((?:[^"\\]|\\.)*)"`)
	// set-tags +a -b
	buttonTags  = regexp.MustCompile(`^(?:\s+[+-][^\s'"<>&=]+)*`)
	asciiSpaces = regexp.MustCompile(`\s+`)
)

func leadingOptions(s string) map[string]string {
	opts := map[string]string{}
	for {
		m := buttonOption.FindStringSubmatch(s)
		if m == nil {
			return opts
		}
		opts[m[1]] = unescapeQuotes(m[2])
		s = s[len(m[0]):]
	}
}

// Wikidot escapes this as UTF-8 and its placeholder byte isn't valid UTF-8.
// Net effect: any markup in the value and you get an empty string.
func specialChars(s string) string {
	if strings.ContainsRune(s, tokenMark) {
		return ""
	}
	return escaper.Replace(s)
}

// buttonRule does [[button edit]] and friends, the page option links.
// Type is case insensitive and "_" == "-". set-tags won't render without
// text="...".
//
// Themes select on onclick (a[onclick*="+lost"]) so the onclick is
// Wikidot's, just WIKITM instead of WIKIDOT. data-button-type is there for
// newer themes.
func buttonRule(p *parser) {
	p.replace(buttonTag, func(m []string) string {
		kind := strings.ReplaceAll(strings.ToLower(m[1]), "_", "-")
		call, ok := buttonCalls[kind]
		if !ok {
			text := strings.ReplaceAll(escaper.Replace(p.msg("button-unknown")), "{type}",
				"<em>"+escaper.Replace(m[1])+"</em>")
			return p.addToken(literal(`<div class="error-block">` + text + "</div>"))
		}

		rest := m[2]
		args := "event"
		if kind == "set-tags" {
			tags := ""
			if strings.EqualFold(m[1], "set-tags") {
				tags = buttonTags.FindString(rest)
				rest = rest[len(tags):]
			} else {
				rest = ""
			}
			// ASCII spaces only, full-width ones stay part of the tag
			args += ", '" + strings.Join(asciiSpaces.Split(strings.TrimSpace(asciiLower(tags)), -1), " ") + "'"
		}
		opts := leadingOptions(rest)

		text, hasText := opts["text"]
		if kind == "set-tags" && !hasText {
			return p.addToken(literal(`<div class="error-block">` +
				escaper.Replace(p.msg("button-tags-text")) + "</div>"))
		}
		label := specialChars(phpTrim(text))
		if text == "" && kind != "set-tags" {
			label = escaper.Replace(p.msg("button-" + kind))
		}

		class := specialChars(opts["class"])
		if class == "" {
			class = "wiki-standalone-button"
		}
		out := `<a class="` + class + `"`
		if style := specialChars(opts["style"]); style != "" {
			out += ` style="` + style + `"`
		}
		out += ` href="javascript:;" onclick="WIKITM.page.listeners.` + call + "(" + escaper.Replace(args) + `)"` +
			` data-button-type="` + kind + `"` + dataAttr("button") + ">" + label + "</a>"
		return p.addToken(literal(out))
	})
}

// PHP strtolower, A-Z only
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
