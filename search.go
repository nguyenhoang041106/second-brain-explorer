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

// letters holds a text twice, rune for rune: in lower case, and in lower case
// without accents.
type letters struct{ exact, plain []rune }

func lettersOf(s string) letters {
	exact := []rune(lowerCase(s))
	plain := make([]rune, len(exact))
	for i, r := range exact {
		plain[i] = withoutAccent(r)
	}
	return letters{exact, plain}
}

// Latin letters up to 0x1eff, which includes all Vietnamese ones.
var plainLetters = func() (table [0x1f00]rune) {
	for i := range table {
		r := rune(i)
		table[i] = r
		if unicode.Is(unicode.Latin, r) {
			table[i] = []rune(norm.NFD.String(string(r)))[0]
		}
	}
	table['đ'] = 'd'
	return
}()

func withoutAccent(r rune) rune {
	if int(r) < len(plainLetters) {
		return plainLetters[r]
	}
	return r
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

const withText = 200 // how many hits come with a snippet; the page shows no more

// Search returns the notes that contain every word, best match first. Upper
// and lower case are the same. A letter typed without an accent also finds the
// letter with one, but an accent that was typed has to be there.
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
			r := []rune(w)
			s := min(count(n.words, r, true), 10) + min(count(n.words, r, false), 10)
			if n.head.find(r, 0) >= 0 {
				s += 100
			}
			if n.where.find(r, 0) >= 0 {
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
			hits = append(hits, Hit{NoteInfo: n.NoteInfo})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return score[hits[i].Path] > score[hits[j].Path] })
	for i := range hits[:min(len(hits), withText)] {
		hits[i].Snippet = v.notes[hits[i].Path].snippet(words)
	}
	return hits
}

// find returns the first place at or after from where word occurs, or -1.
func (l letters) find(word []rune, from int) int {
next:
	for i := from; i+len(word) <= len(l.exact); i++ {
		for k, r := range word {
			if l.plain[i+k] != r && l.exact[i+k] != r {
				continue next
			}
		}
		return i
	}
	return -1
}

func (l letters) upTo(end int) letters { return letters{l.exact[:end], l.plain[:end]} }

// count says how often word occurs, with exactly its accents or with any.
func count(l letters, word []rune, exact bool) int {
	c := 0
	for i := l.find(word, 0); i >= 0; i = l.find(word, i+len(word)) {
		if !exact || slices.Equal(l.exact[i:i+len(word)], word) {
			c++
		}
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
	if title := n.head.exact; n.words.upTo(min(from+len(title), len(n.text))).find(title, from) == from {
		from = skipSpace(from + len(title))
	}
	at := -1
	for _, start := range []int{from, 0} {
		for _, w := range words {
			if i := n.words.find([]rune(w), start); i >= 0 && (at < 0 || i < at) {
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
	hit, shown := make([]bool, hi-lo), n.words.upTo(hi)
	for _, w := range words {
		r := []rune(w)
		for i := shown.find(r, lo); i >= 0; i = shown.find(r, i+1) {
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
