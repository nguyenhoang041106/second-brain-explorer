package main

import (
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// ref is a link as it stands in a note, before looking up where it leads.
type ref struct {
	target string // a name for [[links]], a path for ordinary links
	wiki   bool
}

// Link joins two notes. MissingLink is a link in a note that leads nowhere.
type Link struct{ From, To string }

type MissingLink struct {
	NoteInfo
	Target string
}

type Graph struct {
	Links   []Link
	Missing []MissingLink
}

// readRefs lists a note's links with the same parser that shows the note, so
// the map and the page always agree on what is a link.
func readRefs(from, body string) []ref {
	var out []ref
	seen := map[ref]bool{}
	pc := parser.NewContext()
	pc.Set(keyFrom, from)
	pc.Set(keyResolve, resolver(func(r ref) (string, bool) {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
		return "", false
	}))
	markdown.Parser().Parse(text.NewReader([]byte(body)), parser.WithContext(pc))
	return out
}

// resolve says which note a link leads to. The caller holds v.mu.
func (v *Vault) resolve(r ref) (string, bool) {
	if r.wiki {
		return v.findNote(r.target)
	}
	return v.findPath(r.target)
}

// Links returns every pair of linked notes once, and every link to a note that
// does not exist.
func (v *Vault) Links() Graph {
	v.mu.Lock()
	defer v.mu.Unlock()
	g := Graph{Links: []Link{}, Missing: []MissingLink{}}
	for _, p := range v.order {
		n := v.notes[p]
		to := map[string]bool{p: true} // a link to itself is not shown
		for _, r := range n.refs {
			q, found := v.resolve(r)
			if !found {
				g.Missing = append(g.Missing, MissingLink{n.NoteInfo, r.target})
			} else if !to[q] {
				to[q] = true
				g.Links = append(g.Links, Link{p, q})
			}
		}
	}
	return g
}

// LinkedFrom lists the notes that link to a note.
func (v *Vault) LinkedFrom(p string) []NoteInfo {
	out := []NoteInfo{}
	for _, l := range v.Links().Links {
		if l.To == p {
			n, _ := v.Note(l.From)
			out = append(out, n.NoteInfo)
		}
	}
	return out
}
