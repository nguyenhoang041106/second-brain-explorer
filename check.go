package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// OldNote is a note whose latest date lies too far back.
type OldNote struct {
	NoteInfo
	Date   string // such as 2026-12-25
	Days   int    // how long ago that is
	Said   bool   // the note gives the date itself; otherwise it is the file's
	Status string // from the front matter, if it has one
}

type Check struct {
	Outdated []OldNote // oldest first
	Broken   []MissingLink
}

// Check lists the notes with nothing newer than the given number of days, and
// the links that lead nowhere. Diary pages, named after a date, never go out of
// date.
func (v *Vault) Check(now time.Time, days int) Check {
	c := Check{Outdated: []OldNote{}, Broken: v.Links().Missing}
	today := dayOf(now)
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, p := range v.order {
		n := v.notes[p]
		if diaryPage.MatchString(p) {
			continue
		}
		last, said := dayOf(n.Modified.In(now.Location())), false
		for _, d := range n.dates {
			if !d.After(today) && (!said || d.After(last)) {
				last, said = d, true
			}
		}
		age := int(today.Sub(last).Hours() / 24)
		if age <= days {
			continue
		}
		old := OldNote{NoteInfo: n.NoteInfo, Date: last.Format(time.DateOnly), Days: age, Said: said}
		for _, prop := range n.Props {
			if k := lowerCase(prop.Key); k == "status" || k == "trạng thái" {
				old.Status = prop.Value
			}
		}
		c.Outdated = append(c.Outdated, old)
	}
	slices.SortStableFunc(c.Outdated, func(a, b OldNote) int { return b.Days - a.Days })
	return c
}

var diaryPage = regexp.MustCompile(`(?:^|/)\d{4}-\d{2}-\d{2}[^/]*$`)

// dayOf drops the time of day. Days are kept in UTC, where all are 24 hours.
func dayOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

const datedWords = `(?:last[ _-]?)?(?:updated|modified|reviewed)|date|as of|cập nhật(?: lần cuối)?|ngày(?: cập nhật)?`

var (
	datedKey  = regexp.MustCompile(`(?i)^(?:` + datedWords + `)$`)
	datedLine = regexp.MustCompile(`(?i)^[\s>*_+-]*(?:` + datedWords + `)[*_]*[ \t]*:`)
	heading   = regexp.MustCompile(`^ {0,3}(#{1,6})[ \t]+(.*)$`)
	nowTitle  = regexp.MustCompile(`(?i)current status|^status(?:$|[ ]*[:(,–-])|(?:trạng thái|tình trạng|tình hình) hiện tại`)
)

// readDates finds the dates a note gives for itself: in its front matter, in
// a line such as "Updated: ...", and in its section on the current status.
func readDates(props []Prop, body string) []time.Time {
	var out []time.Time
	for _, p := range props {
		if datedKey.MatchString(p.Key) {
			out = append(out, datesIn(p.Value)...)
		}
	}
	fence, inside := "", 0 // inside is the level of the status heading we are under
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		if m := heading.FindStringSubmatch(line); m != nil {
			if level := len(m[1]); inside == 0 || level <= inside {
				inside = 0
				if nowTitle.MatchString(titleMarks.Replace(m[2])) {
					inside = level
				}
			}
		}
		if inside > 0 || datedLine.MatchString(line) {
			out = append(out, datesIn(line)...)
		}
	}
	return out
}

// Day comes before month in 4/3/2026, as in Vietnam and Britain.
var dateForms = []struct {
	form             *regexp.Regexp
	year, month, day int
}{
	{regexp.MustCompile(`(\d+)[-/.](\d+)[-/.](\d+)((?:[-/.]\d+)*)`), 1, 2, 3}, // or 3, 2, 1: see datesIn
	{regexp.MustCompile(`(?i)(\d{1,2})(?:st|nd|rd|th)? (` + months + `)[a-z]*\.?,? (\d{4})`), 3, 2, 1},
	{regexp.MustCompile(`(?i)\b(` + months + `)[a-z]*\.? (\d{1,2})(?:st|nd|rd|th)?,? (\d{4})`), 3, 1, 2},
	{regexp.MustCompile(`(?i)(\d{1,2}) tháng (\d{1,2})(?: năm|,)? (\d{4})`), 3, 2, 1},
}

const months = "jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec"

func datesIn(s string) []time.Time {
	var out []time.Time
	for _, f := range dateForms {
		for _, m := range f.form.FindAllStringSubmatch(s, -1) {
			y, mo, d := m[f.year], m[f.month], m[f.day]
			if len(y) < 3 && len(d) == 4 {
				y, d = d, y
			}
			if len(y) != 4 || len(d) > 2 || len(m) > 4 && m[4] != "" { // a longer number is no date
				continue
			}
			month, err := strconv.Atoi(mo)
			if err != nil {
				month = strings.Index(months, strings.ToLower(mo))/4 + 1
			}
			year, _ := strconv.Atoi(y)
			day, _ := strconv.Atoi(d)
			t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
			if t.Year() == year && int(t.Month()) == month && t.Day() == day {
				out = append(out, t)
			}
		}
	}
	return out
}
