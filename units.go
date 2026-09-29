package wikitm

import (
	"strconv"
	"strings"
)

// What counts as a unit for the "5 kg" no-break space. Each piece returns
// every length it matches at the start of the text, and combine them with
// seq, alt and opt.

type piece func(s string) []int

func words(ws ...string) piece {
	return func(s string) []int {
		var n []int
		for _, w := range ws {
			if strings.HasPrefix(s, w) {
				n = append(n, len(w))
			}
		}
		return n
	}
}

// µ, &micro;, &#181; or &#xB5;
func symbol(r rune, names ...string) piece {
	return func(s string) []int {
		var n []int
		if strings.HasPrefix(s, string(r)) {
			n = append(n, len(string(r)))
		}
		for _, name := range names {
			if strings.HasPrefix(s, "&"+name+";") {
				n = append(n, len(name)+2)
			}
		}
		if k, ok := numericRef(s, r); ok {
			n = append(n, k)
		}
		return n
	}
}

func numericRef(s string, r rune) (int, bool) {
	if !strings.HasPrefix(s, "&#") {
		return 0, false
	}
	end := strings.IndexByte(s, ';')
	if end < 0 {
		return 0, false
	}
	digits, base := s[2:end], 10
	if strings.HasPrefix(digits, "x") || strings.HasPrefix(digits, "X") {
		digits, base = digits[1:], 16
	}
	v, err := strconv.ParseInt(digits, base, 32)
	return end + 1, err == nil && digits != "" && rune(v) == r
}

func alt(ps ...piece) piece {
	return func(s string) []int {
		var n []int
		for _, p := range ps {
			n = append(n, p(s)...)
		}
		return n
	}
}

func seq(a, b piece) piece {
	return func(s string) []int {
		var n []int
		for _, i := range a(s) {
			for _, j := range b(s[i:]) {
				n = append(n, i+j)
			}
		}
		return n
	}
}

func opt(p piece) piece {
	return func(s string) []int { return append([]int{0}, p(s)...) }
}

var (
	micro = symbol('µ', "micro")
	ohm   = symbol('Ω', "Omega")

	metric = seq(
		opt(alt(words("p", "m", "c", "d", "h", "k", "M", "G", "T"), micro)),
		alt(
			words("m", "g", "s", "t", "A", "K", "N", "J", "W", "C", "V", "F", "S", "T", "H", "B", "L"),
			words("mol", "cd", "rad", "Hz", "Pa", "Wb", "lm", "lx", "Bq", "Gy", "Sv", "kat", "Ohm"),
			ohm,
		),
	)
	computer = seq(
		opt(words("k", "K", "M", "G", "T")),
		words("o", "B", "b", "ops", "Bps", "bps", "flops"),
	)
	money = alt(
		symbol('¢', "cent"),
		seq(opt(words("M")), alt(symbol('£', "pound"), symbol('¥', "yen"), symbol('€', "euro"))),
	)
	degrees = seq(symbol('°', "deg"), opt(words("C", "F")))
	other   = words("%", "pt", "pi", "px", "Mpx", "em", "en", "gal", "lb", "ha", "mbar",
		"N", "S", "E", "O", "W", "NE", "NO", "NW", "SE", "SO", "SW")

	unit = alt(metric, computer, money, degrees, other)
)

// "kg" yes, "kgx" no
func startsWithUnit(s string) bool {
	for _, n := range unit(s) {
		if n == len(s) || !isAlnum(s[n]) {
			return true
		}
	}
	return false
}

func isAlnum(c byte) bool {
	return isDigit(c) || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
