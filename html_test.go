package wikitm

import (
	"slices"
	"strings"
	"testing"
)

// Expected values from Wikidot's preview. The frame URL has a SHA-1 of the
// content, that's how we know they're exact.
func TestHTMLBlockKeepsSource(t *testing.T) {
	tests := []struct{ src, want string }{
		{"[[html]]\n<b>@@x@@</b> @<y>@\n[[/html]]", "<b>@@x@@</b> @<y>@"},
		{"[[html]]\n@@a@@\n[[/html]]", "@@a@@"},
		{"[[html]]\n@<&amp;>@\n[[/html]]", "@<&amp;>@"},
		{"[[html]]\n``a``\n[[/html]]", "``a``"},
		{"[[html]]\n[!-- c --]x\n[[/html]]", "[!-- c --]x"},
		{"[[html]]\n[[module CSS]]\n.a{}\n[[/module]]\n[[/html]]", "[[module CSS]]\n.a{}\n[[/module]]"},
		{"[[html]]\n[[module Rate]]\n[[/html]]", "[[module Rate]]"},
		{"[[html]]\n[[#if 1 | a | b]]\n[[/html]]", "[[#if 1 | a | b]]"},
		{"[[html]]\n[[iftags +x]]\na\n[[/iftags]]\n[[/html]]", "[[iftags +x]]\na\n[[/iftags]]"},
		// [[code]] ran first, its placeholder leaks into the frame
		{"[[html]]\nx\n[[code]]\na\n[[/code]]\ny\n[[/html]]", "x\n\n\n�0�\ny"},
		{"[[html]]a[[/html]]", "a"},
		{"[[HTML]]\na\n[[/HTML]]", "a"},
		{"[[html]] \na\n[[/html]]", " \na"},
	}
	for _, tt := range tests {
		got := Options{}.RenderAll(tt.src).HTMLBlocks
		if !slices.Equal(got, []string{tt.want}) {
			t.Errorf("RenderAll(%q).HTMLBlocks = %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestHTMLBlockBounds(t *testing.T) {
	tests := []struct {
		src    string
		frames int
		text   string // text that must be in the page outside the frames
	}{
		{"x [[html]]\na\n[[/html]]", 0, "x [[html]]"},
		{" [[html]]\na\n[[/html]]", 0, "[[html]]"},
		{"[[html]]\na\n[[/html]]x", 0, "[[/html]]x"},
		{"[[html]]\n@@x\n[[/html]]@@", 0, "[[/html]]@@"},
		{"[[html]]\na [[/html]] b", 1, "b"},
		{"[[html]]\na\n[[/html]]\n[[html]]b[[/html]] c", 2, "c"},
		{"[!--\n[[html]]\nx\n[[/html]]\n--]", 0, ""},
		{"@@[[html]]@@\na\n[[/html]]", 0, "[[/html]]"},
	}
	for _, tt := range tests {
		got := Render(tt.src)
		if n := strings.Count(got, "<iframe"); n != tt.frames {
			t.Errorf("Render(%q) = %q, want %d frames", tt.src, got, tt.frames)
		}
		outside := got
		if i := strings.LastIndex(outside, "</iframe>"); i >= 0 {
			outside = outside[i:]
		}
		if !strings.Contains(outside, tt.text) {
			t.Errorf("Render(%q) = %q, want %q outside the frames", tt.src, got, tt.text)
		}
	}
}

// Wikidot gives the module no body at all here, we do.
func TestHTMLBlockInModuleBody(t *testing.T) {
	host := recordModules{params: map[string]string{}, bodies: map[string]string{}}
	body := "[[html]]\nq %%title%%\n[[/html]]"
	got := Options{Modules: host}.Render("[[module ListPages]]\n" + body + "\n[[/module]]")
	if host.bodies["ListPages"] != body {
		t.Errorf("body = %q, want %q", host.bodies["ListPages"], body)
	}
	if strings.Contains(got, "iframe") || strings.Contains(got, "[[/module]]") {
		t.Errorf("Render = %q, want the module only", got)
	}
}
