package wikitm

import (
	"slices"
	"strings"
	"testing"

	"github.com/WikitTeam/wikit-markup/normalize"
)

// fake host with the pages the include/* cases need
type kakushiPages struct {
	asked [][]string // the names of each IncludeSources call
}

var kakushiSources = map[string]string{
	"inc:plain":      "plain **text**",
	"inc:var":        "[{$a}] [{$b}] [{$a}]",
	"inc:open":       `[[div class="wrap"]]`,
	"inc:close":      "[[/div]]",
	"inc:self":       "x\n[[include inc:self]]",
	"inc:heading":    "+ Included heading",
	"inc:noinc":      "shown\n[[noinclude]]\nonly here\n[[/noinclude]]\nafter",
	"inc:block-base": "[[div class=\"block-{$align}\" style=\"width:{$width};\"]]\nx\n[[/div]]",
	"inc:block":      "[[include inc:block-base width={$width}|width=300px|align={$align}|align=right]]",
	"inc:nested-var": "[[include inc:var a={$x}]]",
	"inc:inline":     "inline text",
	"inc:chain1":     "c1\n[[include inc:chain2]]",
	"inc:chain2":     "c2\n[[include inc:chain3]]",
	"inc:chain3":     "c3\n[[include inc:chain4]]",
	"inc:chain4":     "c4\n[[include inc:chain5]]",
	"inc:chain5":     "c5\n[[include inc:chain6]]",
	"inc:chain6":     "c6\n[[include inc:chain7]]",
	"inc:chain7":     "c7\n[[include inc:chain8]]",
	"inc:chain8":     "c8 end",
	"inc:nbsp-menu":  "* top\n\u00a0* child",
}

// good enoigh for the cases
func pageName(name string) string {
	return strings.TrimRight(strings.ToLower(name), ":")
}

func (k *kakushiPages) IncludeSources(names []string) map[string]string {
	k.asked = append(k.asked, names)
	out := make(map[string]string)
	for _, n := range names {
		if src, ok := kakushiSources[pageName(n)]; ok {
			out[n] = src
		}
	}
	return out
}

func (k *kakushiPages) IncludeError(name string) string {
	if site, _, ok := strings.Cut(strings.TrimPrefix(name, ":"), ":"); ok && strings.HasPrefix(name, ":") {
		return "[[div class=\"error-block\"]]\nサイト " + site + " はプライベート設定である為、includeできません。\n[[/div]]"
	}
	n := pageName(name)
	return "[[div class=\"error-block\"]]\nインクルードを行おうとしたページ、 " + n +
		"は存在しません([/" + n + "/edit/true ページを作成する])\n[[/div]]"
}

func (k *kakushiPages) PageName(written string) string {
	return strings.TrimPrefix(unixName(written), "_default:")
}

// inc:plain is titled "inc plain" and so on
func (k *kakushiPages) PageTitles(names []string) map[string]string {
	out := make(map[string]string)
	for _, n := range names {
		if _, ok := kakushiSources[n]; ok {
			out[n] = strings.Replace(n, ":", " ", 1)
		}
		if n == "blog:_start" {
			out[n] = "_start"
		}
		if n == "system:page-tags" { // one of the pages every site has
			out[n] = "Page Tags"
		}
	}
	return out
}

// the test site is Japanese
var kakushiMessages = map[string]string{
	"bibcite-missing":      "参考文献項目{label}が見つかりません。",
	"bibliography-title":   "参考文献",
	"footnote-block-title": "脚注",
	"table-of-contents":    "目次",
	"toc-close":            "折り畳む",
	"toc-open":             "表示",

	"button-edit":          "編集",
	"button-edit-append":   "追加",
	"button-edit-sections": "セクションを編集",
	"button-history":       "履歴",
	"button-print":         "印刷",
	"button-files":         "ファイル",
	"button-tags":          "タグ",
	"button-source":        "ソースを閲覧",
	"button-backlinks":     "バックリンク",
	"button-talk":          "トーク",
	"button-delete":        "削除",
	"button-rename":        "リネーム",
	"button-site-tools":    "サイトツール",
	"button-edit-meta":     "メタを編集",
	"button-watchers":      "ウォッチャー",
	"button-parent":        "親ページ",
	"button-lock-page":     "ページをロック",
	"button-unknown":       "{type}は有効なボタンタイプではありません",
	"button-tags-text":     "タグ設定ボタンのテキストを設定する必要があります。",
	"gallery-no-page":      "ページの選択中にエラーが発生しました。",
	"gallery-no-images":    "申し訳ないのですが、このページに添付されている画像が見つかりませんでした。",
}

func (k *kakushiPages) Message(id string) string { return kakushiMessages[id] }

// copied from Wikidot's real output for this account
func (k *kakushiPages) RenderUser(name string, avatar bool) string {
	switch strings.ToLower(name) {
	case "kakushi":
		link := `<a href="https://www.wikidot.com/user:info/kakushi" onclick="WIKIDOT.page.listeners.userInfo(1899481); return false;">`
		if avatar {
			return `<span class="printuser avatarhover">` + link +
				`<img class="small" src="https://www.wikidot.com/avatar.php?userid=1899481&amp;amp;size=small&amp;amp;timestamp=1792392032" alt="Kakushi" style="background-image:url(https://www.wikidot.com/userkarma.php?u=1899481)" /></a>` +
				link + `Kakushi</a></span>`
		}
		return `<span class="printuser">` + link + `Kakushi</a></span>`
	case "anonymous":
		return "匿名"
	}
	return `<span class="error-inline"><em>` + escaper.Replace(name) + `</em>に合致するユーザーネームは存在しません</span>`
}

func caseOptions() Options {
	site := &kakushiPages{}
	return Options{Page: Page{FullName: "ptest:case"}, Includes: site, Pages: site, Messages: site, Users: site}
}

// 10 rounds by default (include/chain), host can override
func TestIncludeDepth(t *testing.T) {
	got := Options{Includes: &kakushiPages{}, IncludeDepth: 3}.Render("[[include inc:chain1]]")
	want := "<p>c1</p>\n<p>c2</p>\n<p>c3<br />\n[[include inc:chain4]]</p>"
	if normalize.HTML(got) != normalize.HTML(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// one host call per round, names deduped
func TestIncludeAsksOncePerRound(t *testing.T) {
	host := &kakushiPages{}
	Options{Includes: host}.Render("[[include inc:plain]]\n[[include INC:var]]\n[[include inc:plain]]\n[[include inc:open]]")
	want := [][]string{{"inc:plain", "INC:var", "inc:open"}}
	if !slices.EqualFunc(host.asked, want, slices.Equal) {
		t.Errorf("asked %q, want %q", host.asked, want)
	}
}

func TestIncludeWithoutHost(t *testing.T) {
	got := Render("a\n[[include inc:plain]]\nb")
	if normalize.HTML(got) != normalize.HTML("<p>a</p>\n<p>b</p>") {
		t.Errorf("got %q", got)
	}
}

func TestReadInclude(t *testing.T) {
	cases := []struct {
		src, name, params string
		ok                bool
	}{
		{"[[include a:b]]", "a:b", "", true},
		{"[[include a:b x=1 | y=2]]", "a:b", " x=1 | y=2", true},
		{"[[include a:  b ]]", "a:", "  b ", true},
		{"[[include a\n  x=1\n]]", "a", "\n  x=1\n", true},
		{"[[include a]] b", "", "", false},
		{"[[include a]][[include b]]", "", "", false},
		{"[[include a_b]]", "", "", false},
		{"[[include a]]\r\n", "a", "", true},
		{"[[include a x]] y\nz ]]", "a", " x]] y\nz ", true},
	}
	for _, c := range cases {
		tags := findIncludes(c.src)
		if !c.ok {
			if len(tags) != 0 {
				t.Errorf("%q: found %+v, want none", c.src, tags)
			}
			continue
		}
		if len(tags) != 1 || tags[0].name != c.name || tags[0].params != c.params {
			t.Errorf("%q: found %+v, want name %q params %q", c.src, tags, c.name, c.params)
		}
	}
}

type pageSources map[string]string

func (s pageSources) IncludeSources(names []string) map[string]string {
	out := make(map[string]string)
	for _, n := range names {
		if src, ok := s[n]; ok {
			out[n] = src
		}
	}
	return out
}

func (s pageSources) IncludeError(name string) string { return "missing " + name }

func TestIncludeLimit(t *testing.T) {
	host := pageSources{"a": "aaaaaaaaaa", "b": "bbbbbbbbbb", "c": "cccccccccc"}
	src := "[[include a]]\n[[include b]]\n[[include c]]"
	// a, b: +10 bytes +4 newlines each, minus the 13-byte tag
	got := Options{Includes: host, IncludeLimit: len(src) + 2}.Render(src)
	want := "<p>aaaaaaaaaa</p>\n<p>bbbbbbbbbb</p>\n<p>[[include c]]</p>"
	if normalize.HTML(got) != normalize.HTML(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	// nothing fits, source unchanged
	got = Options{Includes: host, IncludeLimit: len(src)}.Render(src)
	want = "<p>[[include a]]<br />\n[[include b]]<br />\n[[include c]]</p>"
	if normalize.HTML(got) != normalize.HTML(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// self-include x2, doubles every round. Limit has to hold anyway.
func TestIncludeLimitDoubling(t *testing.T) {
	host := pageSources{"x": strings.Repeat("text ", 2000) + "\n[[include x]]\n[[include x]]"}
	got := Options{Includes: host, IncludeDepth: 30, IncludeLimit: 1 << 20}.Render("[[include x]]")
	if n := strings.Count(got, "text "); n == 0 || n*5 > 1<<20 {
		t.Errorf("%d copies of the text", n)
	}
	if !strings.Contains(got, "[[include x]]") {
		t.Error("the includes past the limit should stay as text")
	}
}
