package wikitm

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/WikitTeam/wikit-markup/normalize"
)

// TestLive is like TestCorpus, but diffs against the page as the live site
// shows it (live.html), rendered inside its category template. Reports only.
// Expect noise from modules, users and page variables we can't fill in.
func TestLive(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join(corpusDir, "*", "*"))
	pass, total := 0, 0
	for _, dir := range dirs {
		source, err1 := os.ReadFile(filepath.Join(dir, "page.wikitm"))
		want, err2 := os.ReadFile(filepath.Join(dir, "live.html"))
		meta, ok := readLiveMeta(dir)
		if err1 != nil || err2 != nil || !ok {
			continue
		}
		// has a preview render, that's TestCorpus's page
		if _, err := os.Stat(filepath.Join(dir, "page.html")); err == nil {
			continue
		}
		total++
		site := newLiveSite(filepath.Dir(dir), meta, string(want))
		got := normalize.HTML(site.options().Render(meta.apply(string(source))))
		w := normalize.HTML(string(want))
		name := meta.Site + ":" + meta.Page
		if got == w {
			pass++
			t.Logf("  same  %s", name)
			continue
		}
		gl, wl := lineDiff(got, w)
		t.Logf("  diff  %s: %d lines only in wikitm, %d only on the site", name, gl, wl)
		writeLineDiff("live-"+meta.Site+"-"+filepath.Base(dir), got, w)
	}
	if total == 0 {
		t.Skip("no live pages in " + corpusDir)
	}
	t.Logf("live pages: %d/%d match", pass, total)
}

// meta.json of a live page
type liveMeta struct {
	Site     string   `json:"site"`
	Page     string   `json:"page"`
	Tags     []string `json:"tags"`
	Template *string  `json:"template_source"`
}

func readLiveMeta(dir string) (liveMeta, bool) {
	var m liveMeta
	data, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil || json.Unmarshal(data, &m) != nil {
		return m, false
	}
	return m, true
}

// only fills the handful of page variables we know
func (m liveMeta) apply(source string) string {
	if m.Template == nil {
		return source
	}
	name := m.Page
	if _, after, ok := strings.Cut(m.Page, ":"); ok {
		name = after
	}
	return strings.NewReplacer(
		"%%content%%", source,
		"%%fullname%%", m.Page,
		"%%name%%", name,
		"%%tags%%", strings.Join(m.Tags, " "),
	).Replace(*m.Template)
}

// Includes come from the corpus. Page existence and titles are guessed
// from the live page's own links.
type liveSite struct {
	dir     string // ../corpus/<site>
	meta    liveMeta
	missing map[string]bool
	titles  map[string]string
}

var liveLink = regexp.MustCompile(`<a ([^>]*)>([^<]*)</a>`)
var liveHref = regexp.MustCompile(`href="/([^"/#?]+)"`)

func newLiveSite(dir string, meta liveMeta, live string) liveSite {
	s := liveSite{dir: dir, meta: meta, missing: map[string]bool{}, titles: map[string]string{}}
	for _, m := range liveLink.FindAllStringSubmatch(live, -1) {
		h := liveHref.FindStringSubmatch(m[1])
		if h == nil {
			continue
		}
		if strings.Contains(m[1], `class="newpage"`) {
			s.missing[h[1]] = true
		} else if _, seen := s.titles[h[1]]; !seen {
			s.titles[h[1]] = html.UnescapeString(m[2])
		}
	}
	return s
}

func (s liveSite) options() Options {
	return Options{
		Page: Page{FullName: s.meta.Page, Exists: true, Tags: s.meta.Tags,
			MediaDomain: s.meta.Site + ".wdfiles.com"},
		Includes: s,
		Pages:    s,
		Modules:  s,
		Users:    s,
		Messages: s,
	}
}

// Chinese Wikidot sites
var liveMessages = map[string]string{
	"footnote-block-title": "脚注",
	"table-of-contents":    "目录",
	"toc-close":            "折叠",
	"toc-open":             "展开",
}

func (s liveSite) Message(id string) string { return liveMessages[id] }

func (s liveSite) IncludeSources(names []string) map[string]string {
	out := make(map[string]string)
	for _, n := range names {
		site, page := filepath.Base(s.dir), n
		if strings.HasPrefix(n, ":") {
			var ok bool
			if site, page, ok = strings.Cut(n[1:], ":"); !ok {
				continue
			}
		}
		file := strings.ReplaceAll(unixName(page), ":", "~")
		paths := []string{filepath.Join(filepath.Dir(s.dir), "_includes", strings.ToLower(site), file+".wikitm")}
		if strings.EqualFold(site, filepath.Base(s.dir)) {
			paths = append([]string{filepath.Join(s.dir, file, "page.wikitm")}, paths...)
		}
		for _, p := range paths {
			if src, err := os.ReadFile(p); err == nil {
				out[n] = string(src)
				break
			}
		}
	}
	return out
}

func (s liveSite) IncludeError(name string) string {
	return "[[div class=\"error-block\"]]\n" + name + "\n[[/div]]"
}

func (s liveSite) PageName(written string) string {
	return strings.TrimPrefix(unixName(written), "_default:")
}

func (s liveSite) PageTitles(names []string) map[string]string {
	out := make(map[string]string)
	for _, n := range names {
		if !s.missing[n] {
			out[n] = s.titles[n]
		}
	}
	return out
}

func (s liveSite) RenderModule(name string, params map[string]string, body string) string {
	return ""
}

func (s liveSite) ModuleHasBody(name string) bool { return corpusSite{}.ModuleHasBody(name) }

func (s liveSite) ModuleIsInline(name string) bool { return false }

func (s liveSite) RenderUser(name string, avatar bool) string {
	return `<span class="printuser">` + html.EscapeString(name) + `</span>`
}

// LCS on lines
func lineDiff(got, want string) (onlyGot, onlyWant int) {
	ops := diffLines(strings.Split(got, "\n"), strings.Split(want, "\n"))
	for _, op := range ops {
		switch op[0] {
		case '-':
			onlyGot++
		case '+':
			onlyWant++
		}
	}
	return onlyGot, onlyWant
}

// to WIKITM_CORPUS_DIFFS if set, got is "-", want is "+"
func writeLineDiff(name, got, want string) {
	out := os.Getenv("WIKITM_CORPUS_DIFFS")
	if out == "" {
		return
	}
	ops := diffLines(strings.Split(got, "\n"), strings.Split(want, "\n"))
	os.WriteFile(filepath.Join(out, name+".diff"), []byte(strings.Join(ops, "\n")+"\n"), 0o644)
}

func diffLines(a, b []string) []string {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var ops []string
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			ops = append(ops, " "+a[i])
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			ops = append(ops, "+"+b[j])
			j++
		default:
			ops = append(ops, "-"+a[i])
			i++
		}
	}
	return ops
}
