package wikitm

import (
	"strings"
	"testing"
)

type attachedImages map[string][]string

func (a attachedImages) Images(page string) []string { return a[page] }

// Shapes from scp-wiki's nav:side. The other cases can't cover this, their
// page doesn't exist so all they get is the error.
func TestGalleryAttached(t *testing.T) {
	files := attachedImages{"a:b": {"x.png", "y z.jpg"}}
	tests := []struct {
		name   string
		page   Page
		source string
		want   []string
	}{
		{"images", Page{FullName: "a:b", Exists: true}, `[[gallery size="small"]]`, []string{
			`<div class="gallery-box" id="gallery-box-0" data-wikitm="gallery">`,
			`<div class="gallery-item small">`,
			`<a href="/local--resized-images/a:b/x.png/medium.jpg" data-wikitm="gallery-view"><img src="/local--resized-images/a:b/x.png/small.jpg" alt="" /></a>`,
			`<a href="/local--resized-images/a:b/y z.jpg/medium.jpg" data-wikitm="gallery-view">`,
		}},
		{"original", Page{FullName: "a:b", Exists: true}, `[[gallery size="original"]]`, []string{
			`<div class="gallery-item original">`,
			`<img src="/local--resized-images/a:b/x.png/medium.jpg" alt="" />`,
		}},
		{"none", Page{FullName: "c", Exists: true}, "[[gallery]]", []string{
			`<div class="error-block">Sorry, we couldn't find any images attached to this page.</div>`,
		}},
		{"no page", Page{FullName: "a:b"}, "[[gallery]]", []string{
			`<div class="error-block">Error selecting page.</div>`,
		}},
		{"no viewer", Page{FullName: "a:b", Exists: true}, `[[gallery viewer="no"]]`, []string{
			`<a href="/local--files/a:b/x.png"><img src="/local--resized-images/a:b/x.png/thumbnail.jpg" alt="" /></a>`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Options{Page: tt.page, Files: files}.Render(tt.source)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("got %q\nwant it to hold %q", got, w)
				}
			}
		})
	}
}

// class="with-lb" only when the viewer is on
func TestGalleryViewerLinks(t *testing.T) {
	got := Render("[[gallery]]\n: a.jpg\n: *b.jpg\n[[/gallery]]")
	if strings.Count(got, `data-wikitm="gallery-view"`) != 1 || !strings.Contains(got, `class="with-lb" data-wikitm="gallery-view"`) {
		t.Errorf("got %q", got)
	}
	if got := Render("[[gallery viewer=\"no\"]]\n: a.jpg\n[[/gallery]]"); strings.Contains(got, "gallery-view") {
		t.Errorf("viewer off: %q", got)
	}
}

// ids differ per box
func TestGalleryIDs(t *testing.T) {
	got := Render("[[gallery]]\n: a.jpg\n[[/gallery]]\n\n[[gallery]]\n: b.jpg\n[[/gallery]]")
	if !strings.Contains(got, `id="gallery-box-0"`) || !strings.Contains(got, `id="gallery-box-1"`) {
		t.Errorf("got %q", got)
	}
}

func TestGalleryScriptLinks(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{"[[gallery]]\n: x.png link=\"javascript:alert(1)\"\n[[/gallery]]", `href="/local--files/x.png"`},
		{"[[gallery]]\n: x.png link=\"*javascript://%0aalert(1)\"\n[[/gallery]]", `href="/local--files/x.png"`},
		{"[[gallery]]\n: x.png link=\"\x01vbscript:x\"\n[[/gallery]]", `href="/local--files/x.png"`},
		{"[[gallery]]\n: x.png link=\"https://example.org/\"\n[[/gallery]]", `href="https://example.org/"`},
	}
	for _, tt := range tests {
		got := Render(tt.source)
		if !strings.Contains(got, tt.want) || strings.Contains(strings.ToLower(got), "script:") {
			t.Errorf("Render(%q) = %q, want %s and no script link", tt.source, got, tt.want)
		}
	}
	got := Render("[[gallery]]\n: javascript://%0aalert(1)\n: https://example.org/a.png\n[[/gallery]]")
	if strings.Contains(got, "javascript") || !strings.Contains(got, `href="https://example.org/a.png"`) {
		t.Errorf("Render = %q, want only the https item", got)
	}
}
