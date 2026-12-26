package wikitm

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var sandboxAttr = regexp.MustCompile(`sandbox="([^"]*)"`)

// Frames may only navigate the page after a click.
func TestFrameSandbox(t *testing.T) {
	sources := []string{
		"[[html]]\n<p>x</p>\n[[/html]]",
		"[[html external=\"true\"]]\n<p>x</p>\n[[/html]]",
		"[[embed]]\n<iframe src=\"https://example.com/\"></iframe>\n[[/embed]]",
		"[[iframe https://example.com/]]",
	}
	for _, src := range sources {
		got := Render(src)
		m := sandboxAttr.FindStringSubmatch(got)
		if m == nil {
			t.Errorf("Render(%q) = %q, want a sandbox", src, got)
			continue
		}
		tokens := strings.Fields(m[1])
		if slices.Contains(tokens, "allow-top-navigation") {
			t.Errorf("Render(%q) sandbox = %q, want no allow-top-navigation", src, m[1])
		}
		if !slices.Contains(tokens, "allow-top-navigation-by-user-activation") {
			t.Errorf("Render(%q) sandbox = %q, want allow-top-navigation-by-user-activation", src, m[1])
		}
	}
}

// no allow-same-origin = no cookies or storage for the frame's scripts
func TestHTMLFrameIsolated(t *testing.T) {
	got := Render("[[html]]\n<script>document.cookie</script>\n[[/html]]")
	m := sandboxAttr.FindStringSubmatch(got)
	if m == nil || slices.Contains(strings.Fields(m[1]), "allow-same-origin") {
		t.Errorf("Render = %q, want a sandbox without allow-same-origin", got)
	}
	if strings.Contains(got, "<script>") {
		t.Errorf("Render = %q, want the script only inside srcdoc, escaped", got)
	}
}

func TestFrameRefusedAddresses(t *testing.T) {
	sources := []string{
		"[[iframe javascript:alert(1)]]",
		"[[iframe data:text/html,x]]",
		"[[iframe vbscript:x]]",
		"[[iframe :other-site:page]]",
		"[[embed]]\n<iframe src=\"javascript:alert(1)\"></iframe>\n[[/embed]]",
		"[[embed]]\n<iframe src=\"vbscript:x\"></iframe>\n[[/embed]]",
		"[[embed]]\n<iframe src=\"data:text/html,x\"></iframe>\n[[/embed]]",
		// browsers drop control chars in front
		"[[iframe \x01javascript:alert(1)]]",
		"[[iframe \x08javascript:alert(1)]]",
		"[[iframe \x1fdata:text/html,x]]",
	}
	for _, src := range sources {
		if got := Render(src); strings.Contains(got, "<iframe") {
			t.Errorf("Render(%q) = %q, want no frame", src, got)
		}
	}
}

type fakeHTMLBlocks struct{}

func (fakeHTMLBlocks) InjectedCode(id string) string { return "<!--" + id + "-->" }

func TestHTMLFrameInjectedCode(t *testing.T) {
	got := Options{HTML: fakeHTMLBlocks{}}.Render("[[html]]\nx\n[[/html]]")
	if !strings.Contains(got, `srcdoc="&lt;!--wikitm-html-`) {
		t.Errorf("Render = %q, want the injected code in front of the contents", got)
	}
}

func TestHTMLFrameExternal(t *testing.T) {
	opts := Options{Page: Page{FullName: "news:hello", MediaDomain: "files.example.org"}}
	got := opts.Render("[[html external=\"true\"]]\nx\n[[/html]]")
	if !strings.Contains(got, `src="//files.example.org/local--html/news:hello/`) || strings.Contains(got, "srcdoc") {
		t.Errorf("Render = %q, want a frame loaded from the file domain", got)
	}
	if !strings.Contains(got, " allow-same-origin\"") {
		t.Errorf("Render = %q, want allow-same-origin on the file domain", got)
	}
}

func TestHTMLFrameExternalWithoutFileDomain(t *testing.T) {
	opts := Options{Page: Page{FullName: "news:hello"}}
	got := opts.Render("[[html external=\"true\"]]\nx\n[[/html]]")
	if !strings.Contains(got, `src="/local--html/news:hello/`) {
		t.Errorf("Render = %q, want a frame loaded from this host", got)
	}
	// same host, so no allow-same-origin
	if strings.Contains(got, "allow-same-origin") {
		t.Errorf("Render = %q, want a sandbox without allow-same-origin", got)
	}
}

func TestRelativeIframeNotSameOrigin(t *testing.T) {
	tests := []struct {
		src        string
		sameOrigin bool
	}{
		{"[[iframe /local--files/a/evil.html]]", false},
		{"[[iframe some-page]]", false},
		{"[[iframe https://example.org/x]]", true},
		{"[[iframe //example.org/x]]", true},
	}
	for _, tt := range tests {
		got := Render(tt.src)
		m := sandboxAttr.FindStringSubmatch(got)
		if m == nil {
			t.Errorf("Render(%q) = %q, want a sandboxed frame", tt.src, got)
			continue
		}
		if has := slices.Contains(strings.Fields(m[1]), "allow-same-origin"); has != tt.sameOrigin {
			t.Errorf("Render(%q) = %q, allow-same-origin %v, want %v", tt.src, got, has, tt.sameOrigin)
		}
	}
}
