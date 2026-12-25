package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, dir string) *Vault {
	t.Helper()
	v, err := OpenVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func paths(hits []Hit) []string {
	out := []string{}
	for _, h := range hits {
		out = append(out, h.Path)
	}
	return out
}

func TestListsOnlyNotesAndSkipsHiddenFolders(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "# First\n")
	write(t, d, "sub/b.MD", "no heading")
	write(t, d, "photo.png", "x")
	write(t, d, ".obsidian/c.md", "# hidden")
	var got []string
	for _, n := range open(t, d).Notes() {
		got = append(got, n.Path+"="+n.Title)
	}
	want := []string{"a.md=First", "sub/b.MD=b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestTitleIgnoresFrontMatterAndCode(t *testing.T) {
	d := t.TempDir()
	write(t, d, "x.md", "\ufeff---\r\n# comment: 1\r\n---\r\n```\r\n# not this\r\n```\r\n# Real **title**\r\n")
	if got := open(t, d).Notes()[0].Title; got != "Real title" {
		t.Fatalf("title %q", got)
	}
}

func TestFrontMatterBecomesProperties(t *testing.T) {
	d := t.TempDir()
	write(t, d, "x.md", "---\nstatus: active\ntags:\n  - one\n  - two\nurl: \"http://a:1\"\n---\nBody")
	n, ok := open(t, d).Note("x.md")
	want := []Prop{{"status", "active"}, {"tags", "one, two"}, {"url", "http://a:1"}}
	if !ok || !reflect.DeepEqual(n.Props, want) || strings.TrimSpace(n.Body) != "Body" {
		t.Fatalf("%v %+v body %q", ok, n.Props, n.Body)
	}
}

func TestUnclosedFrontMatterIsKeptAsText(t *testing.T) {
	d := t.TempDir()
	write(t, d, "x.md", "---\nimportant words")
	n, _ := open(t, d).Note("x.md")
	if !strings.Contains(n.Body, "important words") {
		t.Fatalf("text was lost: %q", n.Body)
	}
}

// Expected notes were worked out by reading the sample notes, not by running the app.
func TestSearchSampleNotes(t *testing.T) {
	v := open(t, "sample-notes")
	const p, c, k = "wiki/projects/", "wiki/courses/", "wiki/concepts/"
	cases := []struct {
		q    string
		want []string
	}{
		{"cassette", []string{p + "Bike repair.md"}},
		{"PUMP", []string{p + "Rooftop garden.md", k + "Feedback loop.md"}},
		{"thermostat pump", []string{k + "Feedback loop.md"}},
		{"thermostat cassette", []string{}},
		{"vòng phản hồi", []string{k + "Feedback loop.md", c + "Cà phê pha tay.md"}},
		{"XE MÁY", []string{p + "Đi Đà Lạt.md"}},
		{"水", []string{c + "Tiếng Nhật N5.md"}},
		{`"wet enough"`, []string{k + "Feedback loop.md"}},
		{`"enough wet"`, []string{}},
		{"đổi một thứ", []string{c + "Cà phê pha tay.md"}},
		{"overshoot", []string{k + "PID controller.md"}},
		{"   ", []string{}},
	}
	for _, tc := range cases {
		got := paths(v.Search(tc.q))
		sort.Strings(got)
		sort.Strings(tc.want)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: got %v want %v", tc.q, got, tc.want)
		}
	}
}

func TestSearchFindsBothWaysOfStoringVietnamese(t *testing.T) {
	d := t.TempDir()
	write(t, d, "x.md", norm.NFD.String("Độ ẩm đất"))
	v := open(t, d)
	for _, q := range []string{norm.NFC.String("ẩm đất"), norm.NFD.String("ẩm đất")} {
		if len(v.Search(q)) != 1 {
			t.Errorf("%+q not found", q)
		}
	}
}

func TestTitleMatchComesFirst(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "# Other\n"+strings.Repeat("garden ", 50))
	write(t, d, "b.md", "# Garden\nshort")
	if got := paths(open(t, d).Search("garden")); got[0] != "b.md" {
		t.Fatalf("order %v", got)
	}
}

func TestSnippetMarksTheMatchedWords(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "# T\n"+strings.Repeat("đầu ", 100)+"Con Mèo ngủ "+strings.Repeat("cuối ", 100))
	h := open(t, d).Search("mèo")[0]
	var all, marked string
	for _, s := range h.Snippet {
		all += s.Text
		if s.Hit {
			marked += s.Text
		}
	}
	if marked != "Mèo" || !strings.Contains(all, "Con Mèo ngủ") || len([]rune(all)) > 220 {
		t.Fatalf("marked %q in %q", marked, all)
	}
}

func TestEditsMadeElsewhereShowUp(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "old words")
	write(t, d, "gone.md", "x")
	v := open(t, d)
	write(t, d, "a.md", "brand new words")
	os.Chtimes(filepath.Join(d, "a.md"), time.Now(), time.Now().Add(time.Minute))
	os.Remove(filepath.Join(d, "gone.md"))
	v.Refresh()
	if len(v.Search("brand")) != 1 || len(v.Search("old")) != 0 || len(v.Notes()) != 1 {
		t.Fatal("the app still shows the old files")
	}
}

func TestOpenRejectsMissingFolderAndFile(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "x")
	for _, p := range []string{filepath.Join(d, "none"), filepath.Join(d, "a.md"), ""} {
		if _, err := OpenVault(p); err == nil {
			t.Errorf("%q opened", p)
		}
	}
}

func TestBadBytesAreReportedNotHidden(t *testing.T) {
	d := t.TempDir()
	write(t, d, "bad.md", "good text \xff\xfe end")
	v := open(t, d)
	if len(v.Problems()) != 1 || len(v.Search("good")) != 1 {
		t.Fatalf("problems %v", v.Problems())
	}
}

func TestSnippetLeavesOutMarkdownSigns(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "# My title\n\n## Status\n\n- first **thing**\n> quoted 5 - 3\n")
	got := ""
	for _, s := range open(t, d).Search("thing")[0].Snippet {
		got += s.Text
	}
	if got != "Status first thing quoted 5 - 3 " {
		t.Fatalf("%q", got)
	}
}
