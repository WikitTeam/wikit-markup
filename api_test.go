package wikitm

import (
	"slices"
	"strings"
	"testing"
)

func TestRenderAllReports(t *testing.T) {
	src := "[[include inc:plain]]\n[[[Some Page]]] [[[other]]] [[[Some Page]]]\n\n" +
		"[[code type=\"CSS\"]]\na { }\n[[/code]]\n\n[[html]]\n<b>x</b>\n[[/html]]"
	r := caseOptions().RenderAll(src)
	if !slices.Equal(r.Includes, []string{"inc:plain"}) {
		t.Errorf("Includes = %q", r.Includes)
	}
	if !slices.Equal(r.Links, []string{"some-page", "other"}) {
		t.Errorf("Links = %q", r.Links)
	}
	if len(r.Code) != 1 || r.Code[0] != (CodeBlock{Type: "css", Text: "a { }"}) {
		t.Errorf("Code = %q", r.Code)
	}
	if !slices.Equal(r.HTMLBlocks, []string{"<b>x</b>"}) {
		t.Errorf("HTMLBlocks = %q", r.HTMLBlocks)
	}
}

func TestContexts(t *testing.T) {
	src := "[[include inc:plain]]\n[[toc]]\n+ h\n[[image a.png]] [[image https://x.org/b.png]]\n" +
		"[[span class=\"c\"]]s[[/span]] **b**\n* item\n[[[page]]]"
	cases := []struct {
		ctx       Context
		want, not []string
	}{
		{PageContext, []string{"plain", `id="toc"`, "local--files", `class="c"`}, nil},
		{MessageContext,
			[]string{"[[include inc:plain]]", "[[toc]]", "/local--files/ptest:case/a.png", "https://x.org/b.png", `class="c"`},
			[]string{`id="toc"`}},
		{InlineContext,
			[]string{"[[span", "<strong>b</strong>", "<li>item</li>", `href="/page"`},
			[]string{`class="c"`, "<img"}},
	}
	for _, c := range cases {
		o := caseOptions()
		o.Context = c.ctx
		got := o.Render(src)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("context %d: missing %q in\n%s", c.ctx, w, got)
			}
		}
		for _, w := range c.not {
			if strings.Contains(got, w) {
				t.Errorf("context %d: unexpected %q in\n%s", c.ctx, w, got)
			}
		}
	}
}

func TestMessageSyntax(t *testing.T) {
	tests := []struct{ src, kept, page string }{
		{"[[math]]\nE = mc^2\n[[/math]]", "[[math]]", "<math"},
		{"a [[$ x^2 $]] b", "[[$ x^2 $]]", "<math"},
		{"see [[eref a]]", "[[eref a]]", `class="eref"`},
		{"[[#expr 1 + 1]]", "[[#expr 1 + 1]]", "2"},
		{"[[#if 1 | yes | no ]]", "[[#if 1 | yes | no ]]", "yes"},
		{"[[#ifexpr 1 | yes | no ]]", "[[#ifexpr 1 | yes | no ]]", "yes"},
	}
	for _, tt := range tests {
		if got := (Options{Context: MessageContext}).Render(tt.src); !strings.Contains(got, tt.kept) {
			t.Errorf("message: Render(%q) = %q, want %q kept as text", tt.src, got, tt.kept)
		}
		if got := (Options{}).Render(tt.src); !strings.Contains(got, tt.page) || strings.Contains(got, tt.kept) {
			t.Errorf("page: Render(%q) = %q, want %q and not the tag", tt.src, got, tt.page)
		}
	}
}

func TestMessageFiles(t *testing.T) {
	o := Options{Context: MessageContext}
	if got := o.Render("[[image a.png]] [[file a.pdf]]"); strings.Contains(got, "local--files") {
		t.Errorf("no page: Render = %q, want both tags kept as text", got)
	}
	if got := o.Render("[[image other/a.png]] [[file other/a.pdf]]"); strings.Count(got, "/local--files/other/") != 2 {
		t.Errorf("page/file: Render = %q, want two links to other's files", got)
	}
	o.Page.FullName = "forum:t-1"
	if got := o.Render("[[image a.png]] [[file a.pdf]]"); strings.Count(got, "/local--files/forum:t-1/") != 2 {
		t.Errorf("with page: Render = %q, want two links to forum:t-1's files", got)
	}
}

func TestCollectKeepsEveryBranch(t *testing.T) {
	// bare URLs, [[[links]]] would end the [[#if]] early
	src := "[[iftags +nosuch]]\n[[code]]\na\n[[/code]]\n[[/iftags]]\n\n" +
		"[[#if 0 | yes-branch | no-branch ]]"
	r := Options{}.Collect(src)
	if len(r.Code) != 1 {
		t.Errorf("Code = %q", r.Code)
	}
	if !strings.Contains(r.HTML, "yes-branch") || !strings.Contains(r.HTML, "no-branch") {
		t.Errorf("HTML = %q", r.HTML)
	}
	// normal render: one branch, hidden code block not reported
	r = Options{}.RenderAll(src)
	if strings.Contains(r.HTML, "yes-branch") || len(r.Code) != 0 {
		t.Errorf("RenderAll: HTML = %q, Code = %q", r.HTML, r.Code)
	}
}

func TestText(t *testing.T) {
	got := Options{}.Text("+ Title\n\nSome **bold** text\nnext line\n\n* a\n* b\n\n[[html]]\n<script>x()</script>\n[[/html]]")
	want := "Title\n\nSome bold text\nnext line\n\na\nb"
	if got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}
