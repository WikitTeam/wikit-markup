package wikitm

import (
	"strings"
	"testing"
)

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

func TestPlainSpaces(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"* a\n\u00a0* b", "* a\n * b"},
		{"\u00a0\u00a0# c", "  # c"},
		{"[[div\u00a0\u00a0class=\"x\"]]", "[[div  class=\"x\"]]"},
		{"a\u00a0b", "a\u00a0b"},
		{"a\u00a0\nb", "a\u00a0\nb"},
		{"plain", "plain"},
	}
	for _, tt := range tests {
		if got := plainSpaces(tt.in); got != tt.want {
			t.Errorf("plainSpaces(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPlainSpacesInIncludes(t *testing.T) {
	o := Options{Includes: &kakushiPages{}}
	got := o.Render("[[include inc:nbsp-menu]]")
	want := "<ul><li>top<ul><li>child</li></ul></li></ul>"
	if !strings.Contains(got, want) {
		t.Errorf("Render(include of inc:nbsp-menu) = %q, want it to contain %q", got, want)
	}
}
