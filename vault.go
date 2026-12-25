package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Prop is one line of a note's front matter, such as "status: active".
type Prop struct{ Key, Value string }

// NoteInfo is what the list shows. Path uses forward slashes and is relative
// to the opened folder.
type NoteInfo struct{ Path, Title string }

type Note struct {
	NoteInfo
	Props    []Prop
	Body     string // the text after the front matter
	Modified time.Time

	size  int64
	refs  []ref       // links to other notes
	dates []time.Time // when the note says it was last looked after
	badly bool        // the file is not valid UTF-8
	lower string      // lower-case path

	text        []rune  // searchable text, as shown in snippets
	start       int     // where the body begins in text
	words       letters // text for searching, rune for rune
	head, where letters // title and path for searching
}

// Vault is an opened folder. It only holds an fs.FS, which has no way to write.
type Vault struct {
	files fs.FS

	mu       sync.Mutex
	notes    map[string]*Note
	order    []string
	byName   map[string][]string // lower-case file name without extension -> paths
	problems []string
}

func OpenVault(dir string) (*Vault, error) {
	if dir == "" {
		return nil, errors.New("no folder was given")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("this folder could not be opened: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("this is a file, not a folder")
	}
	v := &Vault{files: os.DirFS(dir), notes: map[string]*Note{}}
	v.Refresh()
	return v, nil
}

func isNote(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// Refresh looks at the folder again and reads only new or changed notes.
func (v *Vault) Refresh() {
	v.mu.Lock()
	defer v.mu.Unlock()
	next := map[string]*Note{}
	var problems []string
	type file struct {
		path string
		info fs.FileInfo
		note *Note // nil when it could not be read
	}
	var changed []*file
	fs.WalkDir(v.files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil && p == "." {
			problems = append(problems, "the folder could not be read")
			return nil
		}
		if err != nil {
			problems = append(problems, p+": could not be read")
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != "." && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !isNote(p) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			problems = append(problems, p+": could not be read")
			return nil
		}
		if n := v.notes[p]; n != nil && n.Modified.Equal(info.ModTime()) && n.size == info.Size() {
			next[p] = n
		} else {
			changed = append(changed, &file{path: p, info: info})
		}
		return nil
	})

	// Reading is mostly waiting for the disk, so several files are read at once.
	var wait sync.WaitGroup
	var taken atomic.Int64
	for range min(8, len(changed)) {
		wait.Go(func() {
			for i := taken.Add(1) - 1; i < int64(len(changed)); i = taken.Add(1) - 1 {
				f := changed[i]
				if raw, err := fs.ReadFile(v.files, f.path); err == nil {
					f.note = parseNote(f.path, raw)
					f.note.Modified, f.note.size = f.info.ModTime(), f.info.Size()
				}
			}
		})
	}
	wait.Wait()
	for _, f := range changed {
		if f.note != nil {
			next[f.path] = f.note
		} else {
			problems = append(problems, f.path+": could not be read")
		}
	}
	for p, n := range next {
		if n.badly {
			problems = append(problems, p+": some characters are not UTF-8 and show as \ufffd")
		}
	}
	sort.Strings(problems)
	v.notes, v.problems = next, problems
	v.order = v.order[:0]
	v.byName = map[string][]string{}
	for p := range next {
		v.order = append(v.order, p)
	}
	sort.Strings(v.order)
	for _, p := range v.order {
		k := nameKey(path.Base(p))
		v.byName[k] = append(v.byName[k], p)
	}
}

func nameKey(name string) string {
	if isNote(name) {
		name = strings.TrimSuffix(name, path.Ext(name))
	}
	return lowerCase(norm.NFC.String(name))
}

// lowerCase changes one rune into exactly one rune, so positions stay the same.
func lowerCase(s string) string { return strings.Map(unicode.ToLower, s) }

// Marks that would otherwise split a phrase such as "just **one** thing".
var marks = strings.NewReplacer("**", "", "[[", "", "]]", "")

// Signs that start a heading, a list item or a quote.
var lineSigns = regexp.MustCompile(`(?m)^[ \t]*(?:#{1,6}|[-*+>])[ \t]+`)

func parseNote(p string, raw []byte) *Note {
	n := &Note{NoteInfo: NoteInfo{Path: p}, badly: !utf8.Valid(raw)}
	s := strings.TrimPrefix(strings.ToValidUTF8(string(raw), "\ufffd"), "\ufeff")
	s = norm.NFC.String(strings.ReplaceAll(s, "\r\n", "\n"))
	front, body := splitFrontMatter(s)
	n.Props, n.Body = parseProps(front), body
	n.Title = findTitle(body)
	if n.Title == "" {
		n.Title = norm.NFC.String(strings.TrimSuffix(path.Base(p), path.Ext(p)))
	}
	n.refs, n.dates = readRefs(p, body), readDates(n.Props, body)
	front = marks.Replace(front)
	n.text = []rune(front + "\n" + marks.Replace(lineSigns.ReplaceAllString(body, "")))
	n.start = utf8.RuneCountInString(front) + 1
	n.lower = lowerCase(norm.NFC.String(p))
	n.words, n.head, n.where = lettersOf(string(n.text)), lettersOf(n.Title), lettersOf(n.lower)
	return n
}

func splitFrontMatter(s string) (front, body string) {
	first, rest, ok := strings.Cut(s, "\n")
	if !ok || strings.TrimRight(first, " \t") != "---" {
		return "", s
	}
	for at := 0; at < len(rest); {
		line, _, more := strings.Cut(rest[at:], "\n")
		if strings.TrimRight(line, " \t") == "---" {
			end := at + len(line)
			if more {
				end++
			}
			return rest[:at], rest[end:]
		}
		if !more {
			break
		}
		at += len(line) + 1
	}
	return "", s // never closed, so it is ordinary text
}

func parseProps(front string) []Prop {
	var out []Prop
	for _, line := range strings.Split(front, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		indented := line[0] == ' ' || line[0] == '\t' || line[0] == '-'
		if ok && !indented {
			value = strings.TrimSpace(value)
			if len(value) > 1 && (value[0] == '[' && value[len(value)-1] == ']' ||
				value[0] == value[len(value)-1] && strings.ContainsRune(`"'`, rune(value[0]))) {
				value = value[1 : len(value)-1]
			}
			out = append(out, Prop{strings.TrimSpace(key), value})
			continue
		}
		// A list item or a continued line belongs to the property above it.
		item := strings.TrimSpace(strings.TrimPrefix(trimmed, "- "))
		if len(out) == 0 {
			out = append(out, Prop{"", item})
		} else if last := &out[len(out)-1]; last.Value == "" {
			last.Value = item
		} else {
			last.Value += ", " + item
		}
	}
	return out
}

var (
	heading1   = regexp.MustCompile(`^ {0,3}#[ \t]+(.+?)(?:[ \t]+#+)?[ \t]*$`)
	titleMarks = strings.NewReplacer("**", "", "`", "", "[[", "", "]]", "")
)

func findTitle(body string) string {
	fence := ""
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
		if m := heading1.FindStringSubmatch(line); m != nil {
			return titleMarks.Replace(m[1])
		}
	}
	return ""
}

func (v *Vault) Notes() []NoteInfo {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := make([]NoteInfo, 0, len(v.order))
	for _, p := range v.order {
		out = append(out, v.notes[p].NoteInfo)
	}
	return out
}

// Problems names files that could not be read, or not completely.
func (v *Vault) Problems() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.problems)
}

// Note finds a note by its exact path from Notes. Any other path is unknown,
// so nothing outside the folder can be asked for.
func (v *Vault) Note(p string) (Note, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	n, ok := v.notes[p]
	if !ok {
		return Note{}, false
	}
	return *n, true
}
