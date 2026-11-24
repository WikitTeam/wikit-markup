package wikitm

import "testing"

func TestCutNoinclude(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a\n[[noinclude]]\nb\n[[/noinclude]]\nc", "a\nc"},
		{"a\n[[NOINCLUDE]]\nb\n[[ / noinclude ]]  \nc", "a\nc"},
		{"[[noinclude]]\nb\n[[/noinclude]]", ""},
		// a tag without a partner is text
		{"a\n[[noinclude]]\nb\nc", "a\n[[noinclude]]\nb\nc"},
		// tags must be alone on their lines
		{"a [[noinclude]]b[[/noinclude]]", "a [[noinclude]]b[[/noinclude]]"},
		{"a\n[[/noinclude]]\nb", "a\n[[/noinclude]]\nb"},
		// the next end tag closes the section
		{"a\n[[noinclude]]\n[[noinclude]]\nb\n[[/noinclude]]\nc\n[[/noinclude]]", "a\nc\n[[/noinclude]]"},
		{"a\n[[noinclude]]\nb\n[[/noinclude]]\nc\n[[noinclude]]\nd\n[[/noinclude]]\ne", "a\nc\ne"},
	}
	for _, c := range cases {
		if got := cutNoinclude(c.in); got != c.want {
			t.Errorf("cutNoinclude(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNoincludeRule(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a\n[[noinclude]]\nb\n[[/noinclude]]\nc", "a\nb\nc"},
		// a tag without a partner is text
		{"a\n[[/noinclude]]\nb", "a\n[[/noinclude]]\nb"},
		{"a\n[[noinclude]]\nb", "a\n[[noinclude]]\nb"},
		{"a [[noinclude]] b", "a [[noinclude]] b"},
	}
	for _, c := range cases {
		p := &parser{src: c.in}
		noincludeRule(p)
		if p.src != c.want {
			t.Errorf("noincludeRule(%q) = %q, want %q", c.in, p.src, c.want)
		}
	}
}
