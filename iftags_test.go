package wikitm

import (
	"strings"
	"testing"

	"github.com/WikitTeam/wikit-markup/normalize"
)

func TestIftags(t *testing.T) {
	page := Page{Exists: true, Tags: []string{"guide", "news"}}
	cases := []struct {
		spec string
		show bool
	}{
		{"", true},
		{"+guide", true},
		{"+guide +draft", false},
		{"-draft", true},
		{"-news", false},
		{"draft news", true},
		{"draft other", false},
		{"+guide -draft", true},
		{"+guide,-news", false},
		{"Guide", false}, // tags are compared as written
	}
	for _, c := range cases {
		src := "[[iftags " + c.spec + "]]\nshown\n[[/iftags]]"
		got := Options{Page: page}.Render(src)
		if strings.Contains(got, "shown") != c.show {
			t.Errorf("[[iftags %s]]: got %q, want shown=%v", c.spec, got, c.show)
		}
	}
	// unsaved page
	if got := (Options{Page: Page{Tags: []string{"guide"}}}).Render("[[iftags +guide]]x[[/iftags]]"); strings.Contains(got, "x") {
		t.Errorf("new page: got %q", got)
	}
}

// The component trick. True leaves [[iftags -]] which always shows. A missing
// param leaves an error message, and its words become tags the page doesn't
// have.
func TestIftagsSwitch(t *testing.T) {
	o := Options{Page: Page{Exists: true, Tags: []string{"a"}}}
	for value, show := range map[string]bool{"true": true, "1": true, "{$x}": false, "yes": false} {
		got := o.Render("[[iftags [[#ifexpr " + value + " == (true) | - ]]]]\nshown\n[[/iftags]]")
		if strings.Contains(got, "shown") != show {
			t.Errorf("%s: got %q, want shown=%v", value, got, show)
		}
	}
}

// Checked on a saved page, not in the preview. [[#if]] output can open or
// close a comment, an [[#if]] inside one can end it.
func TestFunctionsBeforeCommentsAndIftags(t *testing.T) {
	src := "[[iftags [[#ifexpr 1 == 1 | - ]]]]\nT1 SWITCH-ON\n[[/iftags]]\n\n" +
		"T2: [[#if 1 | [!-- | x ]]hidden--]AFTER\n\n" +
		"T3: [!-- [[#if 1 | --] | x ]] INSIDE --]END"
	got := Options{Page: Page{FullName: "ptest:order", Exists: true}}.Render(src)
	want := "<p>T1 SWITCH-ON</p>\n<p>T2: AFTER</p>\n<p>T3: INSIDE —]END</p>"
	if normalize.HTML(got) != normalize.HTML(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
