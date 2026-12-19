package wikitm

import (
	"strings"
	"testing"
)

func TestImageScriptSource(t *testing.T) {
	for _, src := range []string{
		"[[image javascript://x%0aalert(1)]]",
		"[[image \x01javascript:alert(1)]]",
		"[[image vbscript://x]]",
	} {
		if got := Render(src); strings.Contains(got, "<img") {
			t.Errorf("Render(%q) = %q, want it left as text", src, got)
		}
	}
	if got := Render("[[image https://example.org/a.png]]"); !strings.Contains(got, `<img src="https://example.org/a.png"`) {
		t.Errorf("Render = %q, want the image", got)
	}
}
