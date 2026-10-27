package wikitm

import "testing"

func TestUnixName(t *testing.T) {
	cases := []struct{ in, want string }{
		// from the link/fl-* cases
		{"Some Page Title", "some-page-title"},
		{" page-name ", "page-name"},
		{"a&b?c%d=e", "a-b-c-d-e"},
		{"Cat : Page", "cat:page"},
		{"--a--b--", "a-b"},
		{"_page name", "_page-name"},
		{"a_b c", "a-b-c"},
		{"a:_b", "a:_b"},
		{"a_:b", "a:b"},
		{"a-_b", "a-b"},
		{"::a::b::", "a:b"},
		{"a:-:b", "a:b"},
		{"A_B:_C_D", "a-b:_c-d"},
		{"_", "_"},
		{":_a", "_a"},
		{"!!!", ""},
		{"日本語ページ", ""},
		{"x日y", "x-y"},
		{"Café Crème", "cafe-creme"},
		// Wikidot would give "Ł" -> "K", "ä" -> "ae", we don't
		{"Łódź", "lodz"},
		{"Ärger", "arger"},
		{"Straße", "strasse"},
	}
	for _, c := range cases {
		if got := unixName(c.in); got != c.want {
			t.Errorf("unixName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
