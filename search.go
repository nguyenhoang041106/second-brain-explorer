package main

import (
	"slices"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Seg is a piece of a snippet. Hit marks a piece that matches the search.
type Seg struct {
	Text string
	Hit  bool
}

type Hit struct {
	NoteInfo
	Snippet []Seg
}

// terms splits a search into words. Words inside "double quotes" stay together.
func terms(q string) []string {
	q = lowerCase(norm.NFC.String(strings.NewReplacer("“", `"`, "”", `"`).Replace(q)))
	var out []string
	for i, part := range strings.Split(q, `"`) {
		words := strings.Fields(marks.Replace(part))
		if i%2 == 1 && len(words) > 0 {
			words = []string{strings.Join(words, " ")}
		}
		for _, w := range words {
			if !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}

// Search returns the notes that contain every word, best match first. Upper
// and lower case are the same; Vietnamese accents must match.
func (v *Vault) Search(q string) []Hit {
	words := terms(q)
	hits := []Hit{}
	if len(words) == 0 {
		return hits
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	score := map[string]int{}
	for _, p := range v.order {
		n := v.notes[p]
		total := 0
		for _, w := range words {
			s := min(count(n.lower, []rune(w)), 10)
			if strings.Contains(n.head, w) {
				s += 100
			}
			if strings.Contains(n.where, w) {
				s += 20
			}
			if s == 0 {
				total = 0
				break
			}
			total += s
		}
		if total > 0 {
			score[p] = total
			hits = append(hits, Hit{n.NoteInfo, n.snippet(words)})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return score[hits[i].Path] > score[hits[j].Path] })
	return hits
}

// find returns the first place at or after from where word occurs, or -1.
func find(text, word []rune, from int) int {
	for i := from; i+len(word) <= len(text); i++ {
		if text[i] == word[0] && slices.Equal(text[i:i+len(word)], word) {
			return i
		}
	}
	return -1
}

func count(text, word []rune) int {
	c := 0
	for i := find(text, word, 0); i >= 0; i = find(text, word, i+len(word)) {
		c++
	}
	return c
}

func (n *Note) snippet(words []string) []Seg {
	// Prefer a match in the text below the title, then any match.
	skipSpace := func(i int) int {
		for i < len(n.text) && unicode.IsSpace(n.text[i]) {
			i++
		}
		return i
	}
	from := skipSpace(n.start)
	if title := []rune(n.head); find(n.lower[:min(from+len(title), len(n.lower))], title, from) == from {
		from = skipSpace(from + len(title))
	}
	at := -1
	for _, start := range []int{from, 0} {
		for _, w := range words {
			if i := find(n.lower, []rune(w), start); i >= 0 && (at < 0 || i < at) {
				at = i
			}
		}
		if at >= 0 {
			break
		}
	}
	if at < 0 { // only the title or path matched
		at = from
	}
	lo, hi := max(at-60, 0), min(at+140, len(n.text))
	if at >= from {
		lo = max(lo, from)
	}
	for lo > 0 && lo < at && !unicode.IsSpace(n.text[lo-1]) {
		lo++
	}
	for hi < len(n.text) && hi > at+80 && !unicode.IsSpace(n.text[hi]) {
		hi--
	}
	hit := make([]bool, hi-lo)
	for _, w := range words {
		r := []rune(w)
		for i := find(n.lower[:hi], r, lo); i >= 0; i = find(n.lower[:hi], r, i+1) {
			for k := range r {
				hit[i-lo+k] = true
			}
		}
	}
	var out []Seg
	if lo > from {
		out = append(out, Seg{Text: "… "})
	}
	space := true // joins lines and runs of spaces
	for i := lo; i < hi; i++ {
		r := n.text[i]
		if unicode.IsSpace(r) {
			if space {
				continue
			}
			r, space = ' ', true
		} else {
			space = false
		}
		if len(out) == 0 || out[len(out)-1].Hit != hit[i-lo] {
			out = append(out, Seg{Hit: hit[i-lo]})
		}
		out[len(out)-1].Text += string(r)
	}
	if hi < len(n.text) {
		out = append(out, Seg{Text: " …"})
	}
	return out
}
