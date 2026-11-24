package wikitm

import "testing"

func TestRenderReplacesPlaceholders(t *testing.T) {
	p := &parser{}
	p.src = "a" + p.addToken(literal("<b>")) + "b" + p.addToken(literal("</b>"))
	if got, want := p.render(), "a<b>b</b>"; got != want {
		t.Errorf("render() = %q, want %q", got, want)
	}
}

func TestRenderUnknownPlaceholder(t *testing.T) {
	p := &parser{src: "a" + string(tokenMark) + "7" + string(tokenMark) + "b"}
	if got, want := p.render(), "ab"; got != want {
		t.Errorf("render() = %q, want %q", got, want)
	}
}

func TestMarkersInSource(t *testing.T) {
	src := "a" + string(tokenMark) + "0" + string(tokenMark) + "b"
	p := &parser{src: src}
	escapeMarkersRule(p)
	if got := p.render(); got != src {
		t.Errorf("escapeMarkers changed %q into %q", src, got)
	}
}
