package wikitm

import (
	"regexp"
	"strconv"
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

// returns the cleaned value, false = drop it
type attrCheck func(val string) (string, bool)

// Allowed on every block. class/style/id/data-* are Wikidot's, the rest is
// a11y and lang (CJK glyph picking). [[a]] handles href itself.
var commonAttrs = map[string]attrCheck{
	"class": anyValue,
	"style": anyValue,
	"id":    authorID,
	"title": anyValue,
	"lang":  matching(regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$`)),
	"dir":   oneOf("ltr", "rtl", "auto"),
	"role":  matching(regexp.MustCompile(`^[a-z]+( [a-z]+)*$`)),
}

var elementAttrs = map[string]map[string]attrCheck{
	"td":     {"colspan": count, "rowspan": count},
	"th":     {"colspan": count, "rowspan": count},
	"ol":     {"type": oneOf("1", "a", "A", "i", "I")},
	"a":      {"target": oneOf("_blank", "_self", "_parent", "_top")},
	"iframe": {"width": length, "height": length, "frameborder": oneOf("0", "1"), "scrolling": oneOf("yes", "no", "auto"), "align": oneOf("left", "right", "top", "middle", "bottom")},
}

func anyValue(val string) (string, bool) { return val, true }

// prefix so page ids can't clash with the layout's
func authorID(val string) (string, bool) {
	if !strings.HasPrefix(val, "u-") {
		val = "u-" + val
	}
	return val, true
}

func matching(re *regexp.Regexp) attrCheck {
	return func(val string) (string, bool) { return val, re.MatchString(val) }
}

// case sensitive
func oneOf(values ...string) attrCheck {
	return func(val string) (string, bool) {
		for _, v := range values {
			if val == v {
				return v, true
			}
		}
		for _, v := range values {
			if strings.EqualFold(val, v) && !hasCaseTwin(values, v) {
				return v, true
			}
		}
		return "", false
	}
}

func hasCaseTwin(values []string, v string) bool {
	for _, w := range values {
		if w != v && strings.EqualFold(w, v) {
			return true
		}
	}
	return false
}

func count(val string) (string, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil || n < 1 || n > 1000 {
		return "", false
	}
	return strconv.Itoa(n), true
}

var length = matching(regexp.MustCompile(`^[0-9]{1,5}(\.[0-9]{1,3})?(px|%|em)?$`))

// parseAttrs filters a start tag's attributes against what the element
// allows. Order of first appearance, last value wins, empty value = dropped.
func parseAttrs(tag, s string) []attr {
	var order []string
	vals := map[string]string{}
	for _, m := range attrPairs(s) {
		key := m[0]
		if _, seen := vals[key]; !seen {
			order = append(order, key)
		}
		// newlines in values become spaces
		vals[key] = strings.ReplaceAll(unescapeQuotes(m[1]), "\n", " ")
	}
	var out []attr
	for _, key := range order {
		if val, ok := filterAttr(tag, key, vals[key]); ok {
			out = append(out, attr{key, val})
		}
	}
	return out
}

func filterAttr(tag, key, val string) (string, bool) {
	if val == "" || reservedAttr(key) {
		return "", false
	}
	check, ok := commonAttrs[key]
	if !ok {
		check, ok = elementAttrs[tag][key]
	}
	if !ok && (strings.HasPrefix(key, "data-") || strings.HasPrefix(key, "aria-")) && len(key) > 5 {
		check, ok = anyValue, true
	}
	if !ok {
		return "", false
	}
	return check(val)
}

func unescapeQuotes(s string) string {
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
