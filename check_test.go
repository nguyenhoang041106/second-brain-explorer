package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var christmas = time.Date(2026, 12, 25, 10, 30, 0, 0, time.FixedZone("", 7*3600))

func outdated(c Check) []string {
	out := []string{}
	for _, o := range c.Outdated {
		out = append(out, fmt.Sprintf("%s %s %d %v", o.Path, o.Date, o.Days, o.Said))
	}
	return out
}

func same(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Worked out by hand from the dates written in the sample notes.
func TestSampleNotesCheck(t *testing.T) {
	c := open(t, "sample-notes").Check(christmas, 90)
	said := []string{}
	for _, o := range c.Outdated {
		if o.Said {
			said = append(said, fmt.Sprintf("%s %s %d", o.Title, o.Date, o.Days))
		}
	}
	same(t, said, []string{
		"Sleep and memory 2024-12-01 754",
		"Bike repair 2025-08-19 493",
		"Độ ẩm đất 2026-05-21 218",
		"Rooftop garden 2026-06-04 204",
		"Cà phê pha tay 2026-09-14 102",
	})
	if len(c.Broken) != 1 || c.Broken[0].Title != "Weather station" || c.Broken[0].Target != "Noise filtering" {
		t.Errorf("broken links: %v", c.Broken)
	}
}

func TestWaysOfWritingADate(t *testing.T) {
	for text, want := range map[string]string{
		"---\nupdated: 2026-03-04\n---\n":                     "2026-03-04",
		"---\nLast Updated: \"2026-03-04T08:00:00\"\n---\n":   "2026-03-04",
		"---\nlast_modified: 4/3/2026\n---\n":                 "2026-03-04", // day first, as in Vietnam
		"---\ncreated: 2020-01-01\nmodified: 2026-03-04\n---": "2026-03-04",
		"# A\n\n**Last updated:** 4 March 2026\n":             "2026-03-04",
		"# A\n\n> Updated: Mar 4, 2026\n":                     "2026-03-04",
		"# A\n\n- Cập nhật lần cuối: ngày 4 tháng 3 năm 2026": "2026-03-04",
		"# A\n\nNgày: 04-03-2026\n":                           "2026-03-04",
		"## Current status (2026-03-04)\n\nGoing well.\n":     "2026-03-04",
		"## Trạng thái hiện tại\n\nXong ngày 4/3/2026.\n":     "2026-03-04",
		// The latest one counts, and a plan for later is not a sign of life.
		"---\nupdated: 2026-01-02\n---\n## Current status\n\n- 2026-03-04: done\n- next: 2027-05-06\n": "2026-03-04",
		// Smaller headings belong to the section, the next big one ends it.
		"## Current status\n### Now\n4/3/2026\n## Log\n5/6/2026\n": "2026-03-04",
	} {
		d := t.TempDir()
		write(t, d, "A.md", text)
		got := outdated(open(t, d).Check(christmas, 30))
		if w := "A.md " + want + " 296 true"; len(got) != 1 || got[0] != w {
			t.Errorf("%q\n got %q\nwant %q", text, got, w)
		}
	}
}

func TestOtherDatesAreNotTheNotesOwn(t *testing.T) {
	for _, text := range []string{
		"---\ncreated: 2020-01-01\n---\n",
		"He was born on 2006-11-04.\n",
		"## History\n\n2001-02-03\n",
		"```\nUpdated: 2020-01-01\n```\n",
		"Updated: 31/2/2026\n",     // no such day
		"Updated: 2026-13-01\n",    // no such month
		"Updated: 12026-01-01\n",   // part of a longer number
		"Updated: 1/2/2026/77\n",   // not a date
		"Updated: version 1.2.3\n", // not a date
		"Updated: 2027-01-01\n",    // later than today
	} {
		d := t.TempDir()
		write(t, d, "A.md", text)
		changed := time.Date(2026, 8, 1, 12, 0, 0, 0, time.Local)
		os.Chtimes(filepath.Join(d, "A.md"), changed, changed)
		got := outdated(open(t, d).Check(christmas, 90))
		same(t, got, []string{"A.md 2026-08-01 146 false"}) // the file's own date
	}
}

func TestCheckLimitsAndOrder(t *testing.T) {
	d := t.TempDir()
	write(t, d, "B.md", "---\nupdated: 2026-09-25\nstatus: active\n---\n") // 91 days
	write(t, d, "C.md", "---\nupdated: 2026-09-26\n---\n")                 // exactly 90
	write(t, d, "A.md", "---\nupdated: 2026-09-25\n---\n")
	write(t, d, "journal/2025-01-01.md", "Updated: 2025-01-01\n") // a diary page is never out of date
	write(t, d, "Old.md", "---\nupdated: 2024-02-29\n---\n")
	v := open(t, d)
	c := v.Check(christmas, 90)
	same(t, outdated(c), []string{"Old.md 2024-02-29 1030 true", "A.md 2026-09-25 91 true", "B.md 2026-09-25 91 true"})
	if len(c.Outdated) != 3 {
		t.FailNow()
	}
	if c.Outdated[2].Status != "active" {
		t.Error("status is not given")
	}
	if n := len(v.Check(christmas, 30).Outdated); n != 4 {
		t.Errorf("%d notes older than 30 days, want 4", n)
	}
	// Just after midnight in Vietnam it is already the next day there.
	if got := v.Check(time.Date(2026, 12, 26, 0, 5, 0, 0, time.FixedZone("", 7*3600)), 90); got.Outdated[1].Days != 92 || len(got.Outdated) != 4 {
		t.Errorf("after midnight: %v", outdated(got))
	}
}

func TestCheckOnGeneratedNotes(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	d := t.TempDir()
	want := map[string]string{}
	styles := []string{
		"---\nupdated: %[1]d-%02[2]d-%02[3]d\n---\nText.\n",
		"# T\n\nUpdated: %[3]d/%[2]d/%[1]d\n",
		"# T\n\nText 1/1/1999.\n\n## Current status\n\nText, %02[3]d/%02[2]d/%[1]d.\n\n## Old\n\n2026-12-24\n",
		"# T\n\n_Cập nhật: %[1]d-%02[2]d-%02[3]d_\n",
	}
	today := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	for i := range 400 {
		days := r.Intn(700)
		at := today.AddDate(0, 0, -days)
		name := fmt.Sprintf("%03d.md", i)
		write(t, d, name, fmt.Sprintf(styles[i%len(styles)], at.Year(), int(at.Month()), at.Day()))
		if days > 180 {
			want[name] = fmt.Sprintf("%s %d", at.Format("2006-01-02"), days)
		}
	}
	got := map[string]string{}
	last := 1 << 30
	for _, o := range open(t, d).Check(christmas, 180).Outdated {
		got[o.Path] = fmt.Sprintf("%s %d", o.Date, o.Days)
		if o.Days > last {
			t.Error("not in order, oldest first")
		}
		last = o.Days
	}
	if len(want) < 100 || !reflect.DeepEqual(got, want) {
		t.Errorf("%d notes, want %d, or their dates differ", len(got), len(want))
	}
}

func TestCheckIsServed(t *testing.T) {
	c := client{t, NewServer("127.0.0.1:5000", nil)}
	c.open("sample-notes")
	count := func(query string) int {
		var got Check
		if code := c.do("GET", "/api/check"+query, "", &got); code != 200 || len(got.Broken) != 1 {
			t.Fatalf("%s: code %d, %v", query, code, got)
		}
		return len(got.Outdated)
	}
	if all, some := count("?days=0"), count("?days=365"); some < 2 || all <= some {
		t.Errorf("%d and %d notes", all, some)
	}
	if count("?days=x") != count("?days=90") || count("?days=-5") != count("") {
		t.Error("a number that makes no sense should mean 90")
	}
}
