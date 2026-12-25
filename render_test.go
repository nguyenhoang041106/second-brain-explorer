package main

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	d := t.TempDir()
	write(t, d, "wiki/Note One.md", "x")
	write(t, d, "wiki/Độ ẩm.md", "x")
	write(t, d, "wiki/here.md", "x")
	v := open(t, d)
	cases := []struct{ name, src, want, not string }{
		{"wiki link", "[[note one]]", `<a href="#/wiki/Note%20One.md">note one</a>`, ""},
		{"wiki alias", "[[Note One|the note]]", `>the note</a>`, "Note One"},
		{"wiki heading", "[[Note One#Part]]", `href="#/wiki/Note%20One.md"`, ""},
		{"wiki path", "[[wiki/Note One.md]]", `href="#/wiki/Note%20One.md"`, ""},
		{"vietnamese link", "[[Độ ẩm]]", `href="#/wiki/%C4%90%E1%BB%99%20%E1%BA%A9m.md"`, ""},
		{"link in table", "|a|\n|-|\n|[[Note One\\|one]]|", `Note%20One.md">one</a>`, ""},
		{"missing note", "[[Nowhere]]", `class="missing"`, ""},
		{"missing note is escaped", "[[<b>x]]", `&lt;b&gt;x`, "<b>"},
		{"relative link", "[a](Note%20One.md)", `href="#/wiki/Note%20One.md"`, ""},
		{"parent link", "[a](../wiki/here.md#top)", `href="#/wiki/here.md"`, ""},
		{"outside folder", "[a](../../secret.md)", `class="missing"`, ""},
		{"web link", "[a](https://example.com/)", `target="_blank"`, ""},
		{"bare web link", "https://example.com/x", `target="_blank"`, ""},
		{"script link", "[a](javascript:alert(1))", "a", "javascript"},
		{"html is shown as text", "<script>alert(1)</script>", "&lt;script&gt;", "<script"},
		{"inline html", "a <b onclick=x>c", "&lt;b onclick=x&gt;", "<b"},
		{"picture", "![my cat](https://example.com/cat.png)", "[picture: my cat]", "<img"},
		{"embed", "![[plan.png]]", "[picture: plan.png]", "<a"},
		{"code is left alone", "`[[Note One]]`", "<code>[[Note One]]</code>", "<a"},
		{"table", "|a|b|\n|-|-:|\n|1|2|", `<td align="right">2</td>`, "style="},
		{"task", "- [x] done", `type="checkbox"`, ""},
	}
	for _, c := range cases {
		got := v.Render("wiki/here.md", c.src)
		if !strings.Contains(got, c.want) || (c.not != "" && strings.Contains(got, c.not)) {
			t.Errorf("%s: got %s", c.name, got)
		}
	}
}
