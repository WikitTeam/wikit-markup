package wikitm

import (
	"strings"
	"testing"
)

func TestRenderPlainText(t *testing.T) {
	got := Render("hello")
	if !strings.Contains(got, "hello") {
		t.Errorf("Render(%q) = %q, want it to contain %q", "hello", got, "hello")
	}
}
