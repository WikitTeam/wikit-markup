package wikitm

import (
	"strings"
	"testing"
)

// Same as Wikidot but WIKITM., themes match on these strings
func TestOnclickCalls(t *testing.T) {
	tests := []struct {
		name, source string
		want         []string
	}{
		{"footnote", "a[[footnote]]b[[/footnote]]", []string{
			`<a id="footnoteref-1" href="javascript:;" class="footnoteref" onclick="WIKITM.page.utils.scrollToReference('footnote-1')"`,
			`<a href="javascript:;" onclick="WIKITM.page.utils.scrollToReference('footnoteref-1')"`,
		}},
		{"bibcite", "((bibcite x))\n\n[[bibliography]]\n: x : X\n[[/bibliography]]", []string{
			`onclick="WIKITM.page.utils.scrollToReference('bibitem-1')"`,
		}},
		{"equation", "[[math e]]\na\n[[/math]]\n\n[[eref e]] [[eref nowhere]]", []string{
			`<a class="eref" href="javascript:;" onclick="WIKITM.page.utils.scrollToReference('equation-1')"`,
			`<a class="eref" href="javascript:;" onclick="WIKITM.page.utils.scrollToReference('equation-')" data-wikitm="equation-ref">??</a>`,
		}},
		{"toc", "[[toc]]\n\n+ a", []string{
			`onclick="WIKITM.page.listeners.foldToc(event)"`,
			`onclick="WIKITM.page.listeners.unfoldToc(event)"`,
		}},
		{"interwiki", "[wikipedia:Go x]", []string{
			`target="_blank" onclick="window.open(this.href, '_blank'); return false;"`,
		}},
		{"button", "[[button edit]] [[button talk]]", []string{
			`<a class="wiki-standalone-button" href="javascript:;" onclick="WIKITM.page.listeners.editClick(event)" data-button-type="edit" data-wikitm="button">edit</a>`,
			`onclick="WIKITM.page.listeners.talkClick(event)" data-button-type="talk"`,
		}},
		// themes do a[onclick*="+lost"]
		{"set-tags", `[[button set-tags +丢失 -Found text="x"]]`, []string{
			`onclick="WIKITM.page.listeners.updateTagsByButton(event, '+丢失 -found')" data-button-type="set-tags"`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(tt.source)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("Render(%q) = %q\nwant it to hold %q", tt.source, got, w)
				}
			}
		})
	}
}

func TestHooks(t *testing.T) {
	tests := []struct{ source, hook string }{
		{"a[[footnote]]b[[/footnote]]", "footnote-ref"},
		{"a[[footnote]]b[[/footnote]]", "footnote-back"},
		{"((bibcite x))\n\n[[bibliography]]\n: x : X\n[[/bibliography]]", "bibcite"},
		{"[[math e]]\na\n[[/math]]\n\n[[eref e]]", "equation-ref"},
		{"[[toc]]\n\n+ a", "toc-fold"},
		{"[[toc]]\n\n+ a", "toc-unfold"},
		{"[[collapsible]]\na\n[[/collapsible]]", "collapsible-unfold"},
		{"[[collapsible]]\na\n[[/collapsible]]", "collapsible-fold"},
		{"[[tabview]]\n[[tab A]]\na\n[[/tab]]\n[[/tabview]]", "tab"},
		{"[[button edit]]", "button"},
		{"[[gallery]]\n: a.jpg\n[[/gallery]]", "gallery"},
	}
	for _, tt := range tests {
		if got := Render(tt.source); !strings.Contains(got, `data-wikitm="`+tt.hook+`"`) {
			t.Errorf("Render(%q) = %q, want the hook %q", tt.source, got, tt.hook)
		}
	}
}

func TestReservedAttrs(t *testing.T) {
	for _, src := range []string{
		"[[div data-wikitm=\"tab\"]]\nx\n[[/div]]",
		`a [[span data-wikitm-plain="x"]]y[[/span]]`,
	} {
		if got := Render(src); strings.Contains(got, "data-wikitm") {
			t.Errorf("Render(%q) = %q", src, got)
		}
	}
	if got := Render("[[div data-x=\"1\"]]\nx\n[[/div]]"); !strings.Contains(got, `data-x="1"`) {
		t.Errorf("other data-* dropped: %q", got)
	}
}
