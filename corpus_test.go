package wikitm

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/WikitTeam/wikit-markup/normalize"
)

// ../corpus/<site>/<page>/page.wikitm + page.html, not in the repo.
// Skipped if missing.
var corpusDir = filepath.Join("..", "corpus")

// TestCorpus diffs us against real Wikidot output. Never fails, just
// reports the match rate and the top kinds of difference.
//
// We don't have the live data behind modules and users. Pages without
// either (includes count) are "comparable", that rate is the one to watch.
func TestCorpus(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(corpusDir, "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	pass, total := 0, 0
	selfPass, selfTotal := 0, 0
	kinds, selfKinds := map[string]int{}, map[string]int{}
	for _, dir := range dirs {
		source, err := os.ReadFile(filepath.Join(dir, "page.wikitm"))
		if err != nil {
			continue
		}
		want, err := os.ReadFile(filepath.Join(dir, "page.html"))
		if err != nil {
			continue
		}
		total++
		site := newCorpusSite(filepath.Dir(dir))
		got := normalize.HTML(site.options().Render(string(source)))
		w := normalize.HTML(string(want))
		self := !*site.used
		if self {
			selfTotal++
		}
		if got == w {
			pass++
			if self {
				selfPass++
			}
			continue
		}
		kinds[diffKind(got, w)]++
		if self {
			selfKinds[filepath.Base(dir)+": "+diffKind(got, w)]++
			writeDiff(filepath.Base(dir), got, w)
		}
	}
	if total == 0 {
		t.Skip("no corpus pages with page.html in " + corpusDir)
	}
	t.Logf("corpus: %d/%d match (%.1f%%)", pass, total, 100*float64(pass)/float64(total))
	for _, k := range topKinds(kinds, 20) {
		t.Logf("%5d  %s", kinds[k], k)
	}
	if selfTotal > 0 {
		t.Logf("comparable pages (no modules, no users): %d/%d match (%.1f%%)", selfPass, selfTotal, 100*float64(selfPass)/float64(selfTotal))
		for _, k := range topKinds(selfKinds, 50) {
			t.Logf("       %s", k)
		}
	}
}

// set WIKITM_CORPUS_DIFFS to get the first difference of each page as a file
func writeDiff(name, got, want string) {
	out := os.Getenv("WIKITM_CORPUS_DIFFS")
	if out == "" {
		return
	}
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	part := func(s string) string { return s[min(max(0, i-200), len(s)):min(i+300, len(s))] }
	text := "got:\n" + part(got) + "\n\nwant:\n" + part(want) + "\n"
	os.WriteFile(filepath.Join(out, name+".txt"), []byte(text), 0o644)
}

// "<strong", "</p", "<div.footnotes-footer", or "text"
func diffKind(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	if i == len(want) {
		return "extra output"
	}
	// unclosed '<' before i means we're inside a tag
	if open := strings.LastIndexByte(want[:i], '<'); open >= 0 && !strings.Contains(want[open:i], ">") {
		return tagName(want[open:])
	}
	if want[i] == '<' {
		return tagName(want[i:])
	}
	return "text"
}

// "<p", "</div", "<div.collapsible-block"
func tagName(s string) string {
	tag, _, _ := strings.Cut(s, ">")
	name := tag
	if end := strings.IndexByte(tag, ' '); end > 0 {
		name = tag[:end]
	}
	if m := classAttr.FindStringSubmatch(tag); m != nil {
		name += "." + strings.ReplaceAll(m[1], " ", ".")
	}
	return name
}

var classAttr = regexp.MustCompile(` class="([^"]*)"`)

func topKinds(counts map[string]int, n int) []string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), strings.Compare(a, b))
	})
	if len(keys) > n {
		keys = keys[:n]
	}
	return keys
}
