package wikitm

import (
	"reflect"
	"testing"
)

func TestParseAttrs(t *testing.T) {
	tests := []struct {
		in   string
		want []attr
	}{
		{``, nil},
		{`class="a" style="color: red"`, []attr{{"class", "a"}, {"style", "color: red"}}},
		{`class="a" class="b"`, []attr{{"class", "b"}}},
		{`class=""`, nil},
		{`CLASS="a"`, nil},
		{`class='a'`, nil},
		{`class = "a"`, nil},
		{`class="a"title="b"`, []attr{{"class", "a"}}},
		{`id="x"`, []attr{{"id", "u-x"}}},
		{`id="u-x"`, []attr{{"id", "u-x"}}},
		{`onclick="x()" data-x="1" aria-label="l" href="/x"`, []attr{{"data-x", "1"}, {"aria-label", "l"}}},
		{`title="a \"b\" c"`, []attr{{"title", `a "b" c`}}},
		{"class=\"a\nb\"", []attr{{"class", "a b"}}},
		{`hidden="yes" tabindex="1"`, []attr{{"hidden", "hidden"}, {"tabindex", "1"}}},
		{`hidden="no" width="10"`, []attr{{"width", "10"}}},
	}
	for _, tt := range tests {
		if got := parseAttrs(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseAttrs(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
