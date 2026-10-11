package wikitm

import "testing"

func TestTidy(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"well formed", "<p>a <strong>b</strong></p>", "<p>a <strong>b</strong></p>"},
		{"void tags", "a<br>b<hr/>", "a<br />b<hr />"},
		{"crossed", "<strong>a <em>b</strong> c</em>", "<strong>a <em>b</em></strong> <em>c</em>"},
		{"crossed spans", "<em><span>it</em> rest</span>", "<em><span>it</span></em> <span>rest</span>"},
		{"reopened later", "<span><b>x</span></b>", "<span><b>x</b></span>"},
		{"stray end tag", "a</span>b", "ab"},
		{"closes a pending element", "<i><b>x</i></b>y", "<i><b>x</b></i>y"},
		{"space moves out", "a<span> b </span>c", "a <span>b</span> c"},
		{"space moves out twice", "a<b><i> x</i></b>", "a <b><i>x</i></b>"},
		{"empty inline dropped", "a<strong></strong><span class=\"x\"></span>b", "ab"},
		{"blank inline dropped", "a<tt> </tt>b", "a b"},
		{"nested empty dropped", "<p><b><i></i></b>x</p>", "<p>x</p>"},
		{"empty paragraph dropped", "<p> </p><p>a</p>", "<p>a</p>"},
		{"block edges trimmed", "<p> a </p>", "<p>a</p>"},
		{"pre keeps space", "<pre> a </pre>", "<pre> a </pre>"},
		{"empty div dropped", "<div></div>x", "x"},
		{"empty div with class kept", `<div class="c"></div>`, `<div class="c"></div>`},
		{"empty heading with id kept", `<h1 id="toc0"><span></span></h1>`, `<h1 id="toc0"></h1>`},
		{"anchor with name kept", `a<a name="x"></a>b`, `a<a name="x"></a>b`},
		{"empty cell kept", "<td></td>", "<td></td>"},
		{"block ends a paragraph", "<p>a<div>b</div>c</p>", "<p>a</p><div>b</div>c"},
		{"inline reopens in the block", "<p><span>a<div>b</div>c</span></p>", "<p><span>a</span></p><div><span>b</span></div><span>c</span>"},
		{"attribute escaped", `<a href="?a=1&amp;b=&quot;">x</a>`, `<a href="?a=1&amp;b=&quot;">x</a>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tidy(tt.in); got != tt.want {
				t.Errorf("tidy(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}
