package wikitm

import (
	"reflect"
	"testing"
)

func TestParseAttrs(t *testing.T) {
	tests := []struct {
		tag, in string
		want    []attr
	}{
		{"span", ``, nil},
		{"span", `class="a" style="color: red"`, []attr{{"class", "a"}, {"style", "color: red"}}},
		{"span", `class="a" class="b"`, []attr{{"class", "b"}}},
		{"span", `class=""`, nil},
		{"span", `CLASS="a"`, nil},
		{"span", `class='a'`, nil},
		{"span", `class = "a"`, nil},
		{"span", `class="a"title="b"`, []attr{{"class", "a"}}},
		{"div", `id="x"`, []attr{{"id", "u-x"}}},
		{"div", `id="u-x"`, []attr{{"id", "u-x"}}},
		{"div", `onclick="x()" data-x="1" aria-label="l" href="/x"`, []attr{{"data-x", "1"}, {"aria-label", "l"}}},
		{"span", `title="a \"b\" c"`, []attr{{"title", `a "b" c`}}},
		{"span", "class=\"a\nb\"", []attr{{"class", "a b"}}},
		// a11y attrs, values checked
		{"span", `lang="zh-Hans" dir="rtl" role="note"`, []attr{{"lang", "zh-Hans"}, {"dir", "rtl"}, {"role", "note"}}},
		{"span", `lang="not a tag" dir="sideways" role="Note!"`, nil},
		{"span", `data-="x" aria-="y"`, nil},
		// dropped
		{"span", `hidden="yes" tabindex="1" contenteditable="true" width="10"`, nil},
		// td gets colspan
		{"td", `colspan="2" rowspan="x" width="10"`, []attr{{"colspan", "2"}}},
		{"div", `colspan="2"`, nil},
		{"ol", `type="A" start="3"`, []attr{{"type", "A"}}},
		{"ol", `type="q"`, nil},
		{"a", `target="_BLANK"`, []attr{{"target", "_blank"}}},
		{"iframe", `width="100%" height="300" frameborder="0" scrolling="no" align="left"`,
			[]attr{{"width", "100%"}, {"height", "300"}, {"frameborder", "0"}, {"scrolling", "no"}, {"align", "left"}}},
		{"iframe", `width="100;x" frameborder="2"`, nil},
	}
	for _, tt := range tests {
		if got := parseAttrs(tt.tag, tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseAttrs(%q, %q) = %v, want %v", tt.tag, tt.in, got, tt.want)
		}
	}
}
