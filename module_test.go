package wikitm

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// [Name|params|body], shows exactly what we passed to the host
type fakeModules struct {
	withBody []string // names of modules that take a body
	inline   []string // names of inline modules
}

func (f fakeModules) RenderModule(name string, params map[string]string, body string) string {
	var keys []string
	for k, v := range params {
		keys = append(keys, k+"="+v)
	}
	slices.Sort(keys)
	return fmt.Sprintf("[%s|%s|%s]", name, strings.Join(keys, ","), body)
}

func (f fakeModules) ModuleHasBody(name string) bool  { return slices.Contains(f.withBody, name) }
func (f fakeModules) ModuleIsInline(name string) bool { return slices.Contains(f.inline, name) }

func TestModules(t *testing.T) {
	host := fakeModules{withBody: []string{"Outer", "Inner", "ListPages"}, inline: []string{"Span"}}
	tests := []struct {
		name, in, want string
	}{
		{"block module", "a\n[[module Rate]]\nb", "<p>a</p>[Rate||]<p>b</p>"},
		{"parameters", `[[module Rate limit="5" Order = "x"]]`, "[Rate|Order=x,limit=5|]"},
		{"body", "[[module ListPages]]\n* %%title%%\n[[/module]]\nafter",
			"[ListPages||* %%title%%]<p>after</p>"},
		{"body only when the host says so", "[[module Rate]]\nx\n[[/module]]",
			"[Rate||]<p>x<br />\n[[/module]]</p>"},
		{"inline module stays in the paragraph", "[[module Span]]\nb", "<p>[Span||]<br />\nb</p>"},
		// modules inside a module body, Wikidot doesn't allow it
		{"nested module", "[[module Outer]]\n[[module Inner]]\nx\n[[/module]]\n[[/module]]",
			"[Outer||[[module Inner]]\nx\n[[/module]]]"},
		{"nested twice", "[[module Outer]]\n[[module Outer]]\n[[module Inner]]\n[[/module]]\n[[/module]]\n[[/module]]",
			"[Outer||[[module Outer]]\n[[module Inner]]\n[[/module]]\n[[/module]]]"},
		// "]" in a param must not end the tag, both at top level and when
		// counting nesting
		{"bracket in a nested start tag", "[[module ListPages]]\nA\n[[module ListPages separator=\"]\"]]\nB\n[[/module]]\nC\n[[/module]]\nD",
			"[ListPages||A\n[[module ListPages separator=\"]\"]]\nB\n[[/module]]\nC]<p>D</p>"},
		{"module without a body opens no level", "[[module Outer]]\n[[module Plain]]\n[[/module]]",
			"[Outer||[[module Plain]]]"},
		{"output is not tidied", "[[module Rate]]", "[Rate||]"},
		{"block module in a line breaks the paragraph", "a [[module Rate]] b", "<p>a</p>[Rate||]<p>b</p>"},
		{"inline modules side by side", "[[module Span]] [[module Span x=\"1\"]]", "<p>[Span||] [Span|x=1|]</p>"},
		// ]] inside quotes is fine, Wikidot stops at the first one
		{"brackets in a quoted value", `[[module Rate a="x]]y" b="2"]]`, "[Rate|a=x]]y,b=2|]"},
		{"escaped quote in a value", `[[module Rate a="say \"]]\" now"]]`, `[Rate|a=say "]]" now|]`},
		{"value across lines", "[[module Rate a=\"one\n]]two\"]]\nafter", "[Rate|a=one\n]]two|]<p>after</p>"},
		{"unclosed quote ends at the first brackets", "[[module Rate a=\"b]]\ntext \"c\" d\n[[module Rate]]",
			"[Rate||]<p>text &quot;c&quot; d</p>[Rate||]"},
		{"stray quotes after an unclosed quote", "[[module Rate a=\"b]]\nx \" y \" z]]",
			"[Rate||]<p>x &quot; y &quot; z]]</p>"},
		{"brackets in a quoted value of a nested start tag",
			"[[module ListPages]]\nA\n[[module ListPages separator=\"]] [[/module]] x\"]]\nB\n[[/module]]\nC\n[[/module]]\nD",
			"[ListPages||A\n[[module ListPages separator=\"]] [[/module]] x\"]]\nB\n[[/module]]\nC]<p>D</p>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.ReplaceAll(Options{Modules: host}.Render(tt.in), "\n\n", "")
			got = strings.TrimSpace(got)
			if got != tt.want {
				t.Errorf("Render(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}

type recordModules struct{ params, bodies map[string]string }

func (r recordModules) RenderModule(name string, params map[string]string, body string) string {
	for k, v := range params {
		r.params[name+"."+k] = v
	}
	r.bodies[name] = body
	return ""
}
func (recordModules) ModuleHasBody(string) bool  { return true }
func (recordModules) ModuleIsInline(string) bool { return false }

// host should get [[#if]] in params untouched
func TestModuleParamKeepsFunctionCalls(t *testing.T) {
	host := recordModules{params: map[string]string{}, bodies: map[string]string{}}
	src := `[[module AuthorRank user="Kakushi" rows="false" prependLine="%%user_linked%% [[#if %%user_ranked%% | rank %%user_rank%% | not ranked]]"]]
[[/module]]`
	Options{Modules: host}.Render(src)
	want := map[string]string{
		"AuthorRank.user":        "Kakushi",
		"AuthorRank.rows":        "false",
		"AuthorRank.prependLine": "%%user_linked%% [[#if %%user_ranked%% | rank %%user_rank%% | not ranked]]",
	}
	for k, w := range want {
		if got := host.params[k]; got != w {
			t.Errorf("params[%q] = %q, want %q", k, got, w)
		}
	}
	if got := host.bodies["AuthorRank"]; got != "" {
		t.Errorf("body = %q, want empty", got)
	}
}

// ~size bytes, a module with body every few hundred bytes (or none)
func modulePage(size int, modules bool) string {
	var b strings.Builder
	for b.Len() < size {
		if modules {
			b.WriteString("[[module CSS]]\n.a { color: red; }\n[[/module]]\n")
		}
		b.WriteString(strings.Repeat("Some words in a line. ", 15) + "\n\n")
	}
	return b.String()
}

// big page with lots of module bodies, should stay linear
func TestModuleBodiesScaleLinearly(t *testing.T) {
	if testing.Short() {
		t.Skip("timing test")
	}
	host := fakeModules{withBody: []string{"CSS"}}
	render := func(src string) time.Duration {
		best := time.Duration(1 << 62)
		for range 3 {
			start := time.Now()
			Options{Modules: host}.Render(src)
			best = min(best, time.Since(start))
		}
		return best
	}
	small := render(modulePage(250_000, true))
	large := render(modulePage(1_000_000, true))
	plain := render(modulePage(1_000_000, false))
	// 4x size: ~4x time if linear, 16x if quadratic
	if large > 8*small {
		t.Errorf("1 MB with modules took %v, 250 KB took %v: not linear", large, small)
	}
	if large > 4*plain {
		t.Errorf("1 MB with modules took %v, without %v", large, plain)
	}
}

// stray quotes pairing up across tags, same problem
func TestModuleHeadsWithStrayQuotesScaleLinearly(t *testing.T) {
	if testing.Short() {
		t.Skip("timing test")
	}
	host := fakeModules{}
	render := func(size int) time.Duration {
		src := strings.Repeat(`[[module X " \" ]]`, size/18)
		best := time.Duration(1 << 62)
		for range 3 {
			start := time.Now()
			Options{Modules: host}.Render(src)
			best = min(best, time.Since(start))
		}
		return best
	}
	small, large := render(50_000), render(200_000)
	if large > 8*small {
		t.Errorf("200 KB took %v, 50 KB took %v: not linear", large, small)
	}
}

func BenchmarkModuleBodies(b *testing.B) {
	host := fakeModules{withBody: []string{"CSS"}}
	src := modulePage(1_000_000, true)
	for b.Loop() {
		Options{Modules: host}.Render(src)
	}
}

func TestModuleWithoutHost(t *testing.T) {
	if got := Render("a\n\n[[module Rate]]\n\nb"); strings.Contains(got, "module") {
		t.Errorf("Render without a host = %q, want the module gone", got)
	}
}

func TestModuleOutputIsNotTidied(t *testing.T) {
	host := rawModules("<b>unclosed")
	if got := (Options{Modules: host}).Render("[[module X]]"); !strings.Contains(got, "<b>unclosed") ||
		strings.Contains(got, "</b>") {
		t.Errorf("Render = %q, want the module's HTML untouched", got)
	}
}

type rawModules string

func (r rawModules) RenderModule(string, map[string]string, string) string { return string(r) }
func (rawModules) ModuleHasBody(string) bool                               { return false }
func (rawModules) ModuleIsInline(string) bool                              { return false }
