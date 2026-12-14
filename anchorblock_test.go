package wikitm

import (
	"strings"
	"testing"
)

// unknown schemes turn into page names, but "javascript:name" is still a
// script for the browser
func TestAnchorScriptHref(t *testing.T) {
	for _, src := range []string{
		`[[a href="javascript:name"]]x[[/a]]`,
		`[[a href="JavaScript:top"]]x[[/a]]`,
		`[[a href=" vbscript:x"]]x[[/a]]`,
		`[[a_ href="data:text/html,x"]]x[[/a]]`,
	} {
		got := Render(src)
		if strings.Contains(got, `href="javascript:`) || strings.Contains(got, `href="vbscript:`) || strings.Contains(got, `href="data:`) {
			t.Errorf("Render(%q) = %q", src, got)
		}
	}
	if got := Render(`[[a href="javascript:;"]]x[[/a]]`); !strings.Contains(got, `href="javascript:;"`) {
		t.Errorf("javascript:; should stay, got %q", got)
	}
}
