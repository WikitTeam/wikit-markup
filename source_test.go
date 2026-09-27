package wikitm

import "testing"

func TestCleanSource(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"a", "\na\n\n"},
		{"a\r\nb\rc", "\na\nb\nc\n\n"},
		{"a\n   \nb", "\na\n\nb\n\n"},
		{"a\tb", "\na    b\n\n"},
		{"a\n\n\n\nb", "\na\n\nb\n\n"},
		{"a\n\n  \n  b", "\na\n\n  b\n\n"},
		{"\n\n\na", "\n\na\n\n"},
		{"aüüb", "\naüüb\n\n"}, // Wikidot keeps it
		{"a　b", "\na　b\n\n"},   // full-width space is not whitespace here
	}
	for _, tt := range tests {
		p := &parser{src: tt.in}
		cleanSourceRule(p)
		if p.src != tt.want {
			t.Errorf("cleanSource(%q) = %q, want %q", tt.in, p.src, tt.want)
		}
	}
}
