package wikitm

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// no accent to strip but still have an ASCII spelling
var letterSpelling = map[rune]string{
	'ß': "ss", 'ẞ': "ss", 'æ': "ae", 'Æ': "ae", 'œ': "oe", 'Œ': "oe",
	'ø': "o", 'Ø': "o", 'ł': "l", 'Ł': "l", 'đ': "d", 'Đ': "d",
	'ð': "d", 'Ð': "d", 'þ': "th", 'Þ': "th", 'ı': "i", 'ĸ': "k",
	'ŋ': "n", 'Ŋ': "n", 'ƒ': "f", 'ĳ': "ij", 'Ĳ': "ij", 'ŀ': "l", 'Ŀ': "l",
}

// unixName is the fallback page name normalizer, "Some Page Title" ->
// "some-page-title".
//
// We only strip accents off Latin letters. Wikidot's real table also does
// Greek and Cyrillic, some of it badly ("Ж" -> "z", "Я" -> "a"), we don't
// copy that. A host with existing Wikidot pages should do Pages.PageName.
//
// "_" survives only at the start or after ":" (_template etc.).
func unixName(s string) string {
	s = strings.ToLower(asciiLetters(strings.TrimSpace(s)))
	b := []byte(s)
	for i, c := range b {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == ':' || c == '_') {
			b[i] = '-'
		}
	}
	s = string(b)
	if strings.HasPrefix(s, "_") {
		s = ":" + s
	}
	b = []byte(s)
	for i, c := range b {
		if c == '_' && (i == 0 || b[i-1] != ':') {
			b[i] = '-'
		}
	}
	s = strings.Trim(string(b), "-")
	s = squeeze(s, '-')
	s = squeeze(s, ':')
	for _, pair := range [][2]string{{":-", ":"}, {"-:", ":"}, {"_-", "_"}, {"-_", "_"}} {
		s = strings.ReplaceAll(s, pair[0], pair[1])
	}
	// "a:-:b" -> "a::b" here, squeeze again
	s = squeeze(s, ':')
	s = strings.TrimPrefix(s, ":")
	return strings.TrimSuffix(s, ":")
}

// non-Latin stuff is left as is, unixName turns each byte into "-" later
func asciiLetters(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if r < 0x80 {
			b.WriteRune(r)
			continue
		}
		if sp, ok := letterSpelling[r]; ok {
			b.WriteString(sp)
			continue
		}
		if !unicode.Is(unicode.Latin, r) {
			b.WriteRune(r)
			continue
		}
		// keep the base letter if it's ASCII
		d := norm.NFD.String(string(r))
		if base := []rune(d)[0]; base < 0x80 {
			b.WriteRune(base)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func squeeze(s string, c byte) string {
	double := string([]byte{c, c})
	for strings.Contains(s, double) {
		s = strings.ReplaceAll(s, double, string(c))
	}
	return s
}
