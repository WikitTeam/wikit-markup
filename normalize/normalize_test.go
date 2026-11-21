package normalize

import "testing"

func TestHTML(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain text", "a  b\n c", "a b c"},
		{"whitespace around blocks", "\n\n<p>a</p>\n<p> b </p>\n", "<p>a</p>\n<p>b</p>"},
		{"inline whitespace kept", "<p>a <b>b</b> c</p>", "<p>a <b>b</b> c</p>"},
		{"void tags", "a<br />b<hr/>", "a<br>b\n<hr>"},
		{"whitespace around br", "a <br />\n b", "a<br>b"},
		{"attribute order", `<a href="x" class="y">t</a>`, `<a class="y" href="x">t</a>`},
		{"attribute whitespace", `<div style=" color: red;  ">x</div>`, `<div style="color: red;">x</div>`},
		{"entities", "<p>&#39;&quot;&lt;&amp;&nbsp;</p>", "<p>&#39;&#34;&lt;&amp;&nbsp;</p>"},
		{"pre keeps whitespace", "<pre>a\n  b</pre>", "<pre>a\n  b</pre>"},
		{"comments dropped", "a<!-- x -->b", "ab"},
		{"random bibcite id", `<a id="bibcite-1-11950a">1</a>`, `<a id="bibcite-1-X">1</a>`},
		{"random tabview id", `<div id="wiki-tabview-27fd0caa4659a85a5bbcaf5ef236520b"></div><script>new TabView('wiki-tabview-27fd0caa4659a85a5bbcaf5ef236520b')</script>`, `<div id="wiki-tabview-X"></div>
<script>new TabView('wiki-tabview-X')</script>`},
		{"random gallery id", `<div id="gallery-box-277866"></div>`, `<div id="gallery-box-X"></div>`},
		{"hashed html frame id", `<iframe id="wikitm-html-1f3870be274f6c49"></iframe>`, `<iframe id="wikitm-html-X"></iframe>`},
		{"upper case tags", "<P CLASS=a>x</P>", `<p class="a">x</p>`},
		{"front end handlers dropped", `<a class="footnoteref" onclick="WIKIDOT.page.utils.scrollToReference('footnote-1')">1</a>`, `<a class="footnoteref">1</a>`},
		{"wikitm's handlers dropped", `<a href="javascript:;" onclick="WIKITM.page.listeners.foldToc(event)">x</a>`, `<a href="javascript:;">x</a>`},
		{"wikitm's marks dropped", `<a data-wikitm="tab" href="javascript:;">x</a>`, `<a href="javascript:;">x</a>`},
		{"other scripts kept", `<a onclick="X.page.utils.scrollToReference('a')">x</a>`, `<a onclick="X.page.utils.scrollToReference(&#39;a&#39;)">x</a>`},
		{"other handlers kept", `<a onclick="WIKIDOT.page.listeners.userInfo(1); return false;">u</a>`, `<a onclick="WIKIDOT.page.listeners.userInfo(1); return false;">u</a>`},
		{"new window is target", `<a href="x" onclick="window.open(this.href, '_blank'); return false;">x</a>`, `<a href="x" target="_blank">x</a>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTML(tt.in); got != tt.want {
				t.Errorf("HTML(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}
