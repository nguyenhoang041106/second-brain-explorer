package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func pairs(g Graph) []string {
	out := []string{}
	for _, l := range g.Links {
		out = append(out, l.From+" -> "+l.To)
	}
	sort.Strings(out)
	return out
}

func broken(g Graph) []string {
	out := []string{}
	for _, m := range g.Missing {
		out = append(out, m.Path+" -> "+m.Target)
	}
	sort.Strings(out)
	return out
}

func TestLinksOfEveryKindAreFoundOnce(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "[[b]] [[B|again]] [c](sub/c.md) ![[d]] [[a]] `[[e]]` [web](https://x.com/e.md)\n\n```\n[[e]]\n```\n[[gone]] [[gone|x]] [y](sub/no%20file.md) ![[pic.png]] [[#here]]")
	write(t, d, "b.md", "x")
	write(t, d, "sub/c.md", "[up](../a.md)")
	write(t, d, "d.md", "x")
	write(t, d, "e.md", "x")
	g := open(t, d).Links()
	if got, want := pairs(g), []string{"a.md -> b.md", "a.md -> d.md", "a.md -> sub/c.md", "sub/c.md -> a.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("links %v", got)
	}
	if got, want := broken(g), []string{"a.md -> gone", "a.md -> sub/no file.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("missing %v", got)
	}
}

func TestLinksToOtherFilesAreNotBrokenNotes(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "[[scan.PDF]] [[data.xlsx|numbers]] [[Release 1.2]] [[Version 2.0]] [b](b.pdf)")
	write(t, d, "Release 1.2.md", "x")
	v := open(t, d)
	if got := broken(v.Links()); !reflect.DeepEqual(got, []string{"a.md -> Version 2.0"}) {
		t.Errorf("missing %v", got)
	}
	if html := v.Render("a.md", "[[scan.PDF]] [[data.xlsx|numbers]]"); html != "<p>scan.PDF numbers</p>\n" {
		t.Errorf("shown as %s", html)
	}
}

// Worked out by reading the sample notes.
func TestSampleNotesLinks(t *testing.T) {
	v := open(t, "sample-notes")
	if got, want := broken(v.Links()), []string{"wiki/projects/Weather station.md -> Noise filtering"}; !reflect.DeepEqual(got, want) {
		t.Errorf("missing %v", got)
	}
	var got []string
	for _, n := range v.LinkedFrom("wiki/projects/Rooftop garden.md") {
		got = append(got, n.Title)
	}
	want := []string{"2026-12-20", "Feedback loop", "Index", "Log", "Rules for this folder", "Weather station", "Độ ẩm đất"}
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("linked from %v", got)
	}
	if n := len(v.LinkedFrom("wiki/concepts/Sleep and memory.md")); n != 0 {
		t.Errorf("%d links to a note that has none", n)
	}
}

func TestABrokenLinkIsRepairedWhenTheNoteAppears(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "[[later]]")
	v := open(t, d)
	if len(v.Links().Missing) != 1 {
		t.Fatal("not reported")
	}
	write(t, d, "new/later.md", "x")
	v.Refresh()
	if g := v.Links(); len(g.Missing) != 0 || len(g.Links) != 1 {
		t.Fatalf("%+v", g)
	}
}

// The notes are generated from a known list of links, so the right answer is
// known without asking the app.
func TestLinksInGeneratedNotes(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	d := t.TempDir()
	names := make([]string, 300)
	for i := range names {
		names[i] = fmt.Sprintf("thư mục %d/Ghi chú %d.md", i%7, i)
	}
	wantLinks, wantMissing := map[string]bool{}, map[string]bool{}
	for i, from := range names {
		var b strings.Builder
		fmt.Fprintf(&b, "---\nrelated: \"[[not counted %d]]\"\n---\n# Ghi chú %d\n\n", i, i)
		for range r.Intn(8) {
			j := r.Intn(len(names))
			to := names[j]
			short := strings.TrimSuffix(to[strings.Index(to, "/")+1:], ".md")
			switch r.Intn(7) {
			case 0:
				fmt.Fprintf(&b, "Xem [[%s]].\n", short)
			case 1:
				fmt.Fprintf(&b, "- **[[%s|tên khác]]**\n", strings.ToUpper(short))
			case 2:
				fmt.Fprintf(&b, "> [[%s#Phần 2]]\n\n", to)
			case 3:
				fmt.Fprintf(&b, "| a |\n|---|\n| [[%s\\|x]] |\n\n", short)
			case 4:
				fmt.Fprintf(&b, "[link](<../%s>)\n", to)
			case 5: // in code, so not a link
				fmt.Fprintf(&b, "\n`[[%s]]`\n\n```\n[[%s]]\n```\n\n", short, short)
				continue
			case 6:
				gone := fmt.Sprintf("Không có %d", r.Intn(50))
				fmt.Fprintf(&b, "* [[%s]]\n\n", gone)
				wantMissing[from+" -> "+gone] = true
				continue
			}
			if to != from {
				wantLinks[from+" -> "+to] = true
			}
		}
		write(t, d, from, b.String())
	}
	keys := func(m map[string]bool) []string {
		out := []string{}
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	g := open(t, d).Links()
	if len(wantLinks) < 500 || len(wantMissing) < 50 {
		t.Fatal("too few links generated to mean anything")
	}
	if got, want := pairs(g), keys(wantLinks); !reflect.DeepEqual(got, want) {
		t.Errorf("%d links, want %d", len(got), len(want))
	}
	if got, want := broken(g), keys(wantMissing); !reflect.DeepEqual(got, want) {
		t.Errorf("%d missing, want %d", len(got), len(want))
	}
}

func TestMapAndLinkedFromAreServed(t *testing.T) {
	c := client{t, NewServer("127.0.0.1:5000", nil)}
	c.open("sample-notes")
	var g Graph
	c.do("GET", "/api/links", "", &g)
	var n struct{ LinkedFrom []NoteInfo }
	c.do("GET", "/api/note?path=wiki/concepts/PID%20controller.md", "", &n)
	if len(g.Links) == 0 || len(n.LinkedFrom) != 3 { // Index, Control theory basics, Feedback loop
		t.Fatalf("%d links, linked from %v", len(g.Links), n.LinkedFrom)
	}
}
