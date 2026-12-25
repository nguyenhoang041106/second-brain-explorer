package main

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

func TestLettersWithoutAccentsMatchLettersWithThem(t *testing.T) {
	d := t.TempDir()
	write(t, d, "1.md", "Độ ẩm đất")
	write(t, d, "2.md", "do am dat")
	write(t, d, "3.md", "đo âm đạt")
	write(t, d, "4.md", "Café, Übung")
	write(t, d, "5.md", "がく")
	v := open(t, d)
	for q, want := range map[string][]string{
		"do am dat":   {"1.md", "2.md", "3.md"},
		`"DO AM DAT"`: {"1.md", "2.md", "3.md"},
		"độ ẩm":       {"1.md"}, // an accent that was typed has to be there
		"độ am":       {"1.md"},
		"âm":          {"3.md"},
		"đ":           {"1.md", "3.md"},
		"cafe ubung":  {"4.md"},
		"か":           {}, // only Latin letters lose their marks
		"が":           {"5.md"},
	} {
		got := paths(v.Search(q))
		sort.Strings(got)
		if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v want %v", q, got, want)
		}
	}
}

func TestExactAccentsComeFirst(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "cảm biến, cấm, cắm")
	write(t, d, "b.md", "quả cam, nước cam")
	if got := paths(open(t, d).Search("cam")); !reflect.DeepEqual(got, []string{"b.md", "a.md"}) {
		t.Errorf("order %v", got)
	}
}

func TestSnippetMarksAccentedMatch(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "# T\nĐo độ ẩm đất mỗi ngày")
	marked := ""
	for _, s := range open(t, d).Search(`"do am"`)[0].Snippet {
		if s.Hit {
			marked += s.Text
		}
	}
	if marked != "độ ẩm" {
		t.Errorf("marked %q", marked)
	}
}

func TestOnlyTheBestHitsCarryText(t *testing.T) {
	d := t.TempDir()
	for i := range 250 {
		write(t, d, fmt.Sprintf("%03d.md", i), "word")
	}
	write(t, d, "zzz.md", "word word word")
	hits := open(t, d).Search("word")
	if len(hits) != 251 || hits[0].Path != "zzz.md" || len(hits[199].Snippet) == 0 || hits[200].Snippet != nil {
		t.Errorf("%d hits, first %s", len(hits), hits[0].Path)
	}
}
