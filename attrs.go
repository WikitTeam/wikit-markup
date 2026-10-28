package wikitm

import (
	"regexp"
	"strings"
)

type attr struct{ key, val string }

// Only the start, attrPairs finds the end. Like Wikidot we ignore CLASS="a",
// single quotes, spaces around "=" and class="a"title="b".
var attrPair = regexp.MustCompile(`(?:^|\s)([a-z][a-z0-9_:-]*)="`)

var attrNext = regexp.MustCompile(`^\s*[a-z][a-z0-9_:-]*="`)

// attrPairs lets values contain quotes. A value ends at the quote that's
// followed by the next name=" or only whitespace, style="background:
// url("x.png")" works. Fallback is the first quote.
func attrPairs(s string) [][2]string {
	var out [][2]string
	i := 0
	// match on all of s, otherwise a glued name looks like it's at ^
	for _, loc := range attrPair.FindAllStringSubmatchIndex(s, -1) {
		if loc[0] < i {
			continue // inside the previous value
		}
		name := s[loc[2]:loc[3]]
		start := loc[1]
		end, first := -1, -1
		for k := start; k < len(s); k++ {
			if s[k] == '\\' {
				k++
				continue
			}
			if s[k] != '"' {
				continue
			}
			if first < 0 {
				first = k
			}
			if rest := s[k+1:]; strings.TrimSpace(rest) == "" || attrNext.MatchString(rest) {
				end = k
				break
			}
		}
		if end < 0 {
			end = first
		}
		if end < 0 {
			break
		}
		out = append(out, [2]string{name, s[start:end]})
		i = end + 1
	}
	return out
}

// everything a block may pass through, besides data-* and aria-*. [[a]]
// handles href itself.
var allowedAttrs = setOf(
	"accept", "align", "alt", "autocapitalize", "autoplay", "background",
	"bgcolor", "border", "buffered", "checked", "cite", "class", "cols",
	"colspan", "contenteditable", "controls", "coords", "datetime", "decoding",
	"default", "dir", "dirname", "disabled", "download", "draggable", "for",
	"form", "frameborder", "headers", "height", "hidden", "high", "hreflang",
	"id", "inputmode", "ismap", "itemprop", "kind", "label", "lang", "list",
	"loop", "low", "max", "maxlength", "min", "minlength", "multiple", "muted",
	"name", "optimum", "pattern", "placeholder", "poster", "preload",
	"readonly", "required", "reversed", "role", "rows", "rowspan", "scope",
	"scrolling", "selected", "shape", "size", "sizes", "span", "spellcheck",
	"src", "srclang", "srcset", "start", "step", "style", "tabindex", "target",
	"title", "translate", "type", "usemap", "value", "width", "wrap",
)

// on or off. true, t, 1, yes turn them on, tidy writes hidden="hidden"
var booleanAttrs = setOf(
	"autoplay", "checked", "controls", "default", "disabled", "hidden",
	"ismap", "loop", "multiple", "muted", "readonly", "required", "reversed",
	"selected",
)

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// parseAttrs keeps the allowed attributes, in order of first appearance.
// Last value wins, empty value = dropped.
func parseAttrs(s string) []attr {
	var order []string
	vals := map[string]string{}
	for _, m := range attrPairs(s) {
		key := m[0]
		if _, seen := vals[key]; !seen {
			order = append(order, key)
		}
		// newlines in values become spaces
		vals[key] = strings.ReplaceAll(unquote(m[1]), "\n", " ")
	}
	var out []attr
	for _, key := range order {
		if val, ok := filterAttr(key, vals[key]); ok {
			out = append(out, attr{key, val})
		}
	}
	return out
}

func filterAttr(key, val string) (string, bool) {
	allowed := allowedAttrs[key] || strings.HasPrefix(key, "data-") || strings.HasPrefix(key, "aria-")
	if !allowed || val == "" {
		return "", false
	}
	if booleanAttrs[key] {
		switch strings.ToLower(val) {
		case "true", "t", "1", "yes":
			return key, true
		}
		return "", false
	}
	// prefix so page ids can't clash with the layout's
	if key == "id" && !strings.HasPrefix(val, "u-") {
		val = "u-" + val
	}
	return val, true
}

func unquote(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && (s[i+1] == '"' || s[i+1] == '\\') {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func attrString(attrs []attr) string {
	var b strings.Builder
	for _, a := range attrs {
		b.WriteString(" " + a.key + `="` + escaper.Replace(a.val) + `"`)
	}
	return b.String()
}
