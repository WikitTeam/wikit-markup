package wikitm

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// command (\alpha, \{), number, letter, one of { } ^ _ & ~ ' , or any other
// char which we treat as an operator
type texToken struct {
	kind     byte   // 'c' command, 'n' number, 'l' letter, 'o' other, or the character itself
	text     string // the command name without "\", or the characters
	pos, end int    // where the token is in the source
}

func lexTeX(s string) []texToken {
	var toks []texToken
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		start := i
		switch {
		case r == '%':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		case unicode.IsSpace(r):
			i += size
			continue
		case r == '\\':
			j := i + 1
			switch {
			case j < len(s) && isASCIILetter(s[j]):
				for j < len(s) && isASCIILetter(s[j]) {
					j++
				}
			case j < len(s):
				_, n := utf8.DecodeRuneInString(s[j:])
				j += n
			}
			toks = append(toks, texToken{kind: 'c', text: s[i+1 : j], pos: start, end: j})
			i = j
			continue
		case r >= '0' && r <= '9', r == '.' && i+1 < len(s) && isDigit(s[i+1]):
			j := i
			for j < len(s) && isDigit(s[j]) {
				j++
			}
			if j+1 < len(s) && s[j] == '.' && isDigit(s[j+1]) {
				j++
				for j < len(s) && isDigit(s[j]) {
					j++
				}
			}
			if j == i { // ".5"
				j++
				for j < len(s) && isDigit(s[j]) {
					j++
				}
			}
			toks = append(toks, texToken{kind: 'n', text: s[i:j], pos: start, end: j})
			i = j
			continue
		case unicode.IsLetter(r):
			toks = append(toks, texToken{kind: 'l', text: s[i : i+size], pos: start, end: i + size})
		case strings.ContainsRune("{}^_&~'", r):
			toks = append(toks, texToken{kind: byte(r), text: s[i : i+size], pos: start, end: i + size})
		default:
			toks = append(toks, texToken{kind: 'o', text: s[i : i+size], pos: start, end: i + size})
		}
		i += size
	}
	return toks
}

func isASCIILetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
