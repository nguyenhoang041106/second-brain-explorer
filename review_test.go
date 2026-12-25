package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestTitleKeepsASharpSign(t *testing.T) {
	for text, want := range map[string]string{
		"# Notes on C#": "Notes on C#", "# Closed ##": "Closed", "# A # b": "A # b", "# #12 fix": "#12 fix",
	} {
		if got := findTitle(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

func TestStatusCodesAreNotTheStatus(t *testing.T) {
	if d := readDates(nil, "## Status codes\n\n404 since 2020-01-01\n"); len(d) != 0 {
		t.Error(d)
	}
	for _, h := range []string{"Status", "Status:", "**Status** (June)", "Project: current status"} {
		if d := readDates(nil, "## "+h+"\n\n2020-01-01\n"); len(d) != 1 {
			t.Errorf("%q is not seen as a status heading", h)
		}
	}
}

func TestOnlyWebAndMailAddressesCanBeClicked(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "x")
	got := open(t, d).Render("a.md", "<ms-settings:about> <file:///c:/x.exe> <me@example.com> <https://example.com>")
	if strings.Contains(got, `href="ms-`) || strings.Contains(got, `href="file`) || strings.Count(got, "<a ") != 2 || !strings.Contains(got, "ms-settings:about file:///c:/x.exe") {
		t.Error(got)
	}
}

func TestAFolderThatDisappearsIsReported(t *testing.T) {
	d := filepath.Join(t.TempDir(), "notes")
	write(t, d, "a.md", "x")
	v := open(t, d)
	os.RemoveAll(d)
	v.Refresh()
	if p := v.Problems(); len(p) != 1 || p[0] != "the folder could not be read" {
		t.Errorf("%q", p)
	}
}

var (
	anyTag  = regexp.MustCompile(`<[^>]*>`)
	safeTag = regexp.MustCompile(`^<(?:/?(?:p|h[1-6]|ul|li|em|strong|del|code|pre|blockquote|table|thead|tbody|tr|a)|/?(?:th|td)(?: align="\w+")?|(?:hr|br)|/?ol(?: start="\d+")?|code class="language-[^"<>]*"|pre class="html"|input [a-z ="]*|a href="(?:|#[^"<>]*|https?://[^"<>]*|mailto:[^"<>]*)"[^<>]*|(?:span|/span)[^<>]*)>$`)
	event   = regexp.MustCompile(`(?i)\s(?:on\w+|style|src)\s*=`)
)

// Whatever a note holds, reading it must not fail and its page must be harmless.
func FuzzNote(f *testing.F) {
	for _, s := range []string{
		"---\na: b\n---\n# T\n[[a|b]] ![[p.png]] [x](javascript:alert(1)) <img src=x onerror=alert(1)>",
		"<script>alert(1)</script>\n\n[a](data:text/html,x) <javascript:alert(1)> [[javascript:alert(1)]]",
		"| a | b |\n|:-|-:|\n| [[x\\|y]] | `z` |\n\n- [ ] do\n1) x\n\n```js\" onclick=\"x\nq\n```",
		"[x][1]\n\n[1]: <JaVaScRiPt:alert(1)> \"onclick=\"\n\n## Status\n1/2/2026\nUpdated: 3 tháng 4 năm 2026\n\xff",
		"[[\"><b>]] [a](\"onmouseover=\"x) https://x.com/\"onclick=\"a ẩ\u0301",
	} {
		f.Add([]byte(s), "am")
	}
	f.Fuzz(func(t *testing.T, raw []byte, q string) {
		n := parseNote("d/x.md", raw)
		v := &Vault{notes: map[string]*Note{"d/x.md": n}, order: []string{"d/x.md"}, byName: map[string][]string{"x": {"d/x.md"}}}
		html := v.Render(n.Path, n.Body)
		for _, tag := range anyTag.FindAllString(html, -1) {
			if !safeTag.MatchString(tag) || event.MatchString(regexp.MustCompile(`"[^"]*"`).ReplaceAllString(tag, `""`)) {
				t.Errorf("unsafe tag %q from %q", tag, raw)
			}
		}
		v.Links()
		v.Check(time.Now(), 0)
		for _, h := range v.Search(q) {
			for _, s := range h.Snippet {
				if !utf8.ValidString(s.Text) {
					t.Errorf("broken text %q", s.Text)
				}
			}
		}
		if len(n.text) != len(n.words.exact) || strings.Contains(n.Title, "\n") {
			t.Error("text and search text differ")
		}
	})
}
