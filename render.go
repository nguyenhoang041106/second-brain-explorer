package main

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/unicode/norm"
)

var (
	keyResolve = parser.NewContextKey()
	keyFrom    = parser.NewContextKey()
)

// Files that notes often link to, but that this app does not open. A name such as
// "Release 1.2" also has a dot, so only known endings count.
var otherFile = regexp.MustCompile(`(?i)\.(?:pdf|png|jpe?g|gif|svg|webp|bmp|heic|docx?|xlsx?|pptx?|csv|txt|html?|zip|mp3|m4a|wav|mp4|mov|canvas|base)$`)

// resolver says which note a link leads to, if there is one.
type resolver func(ref) (string, bool)

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.Strikethrough, extension.Linkify, extension.TaskList,
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute))),
	goldmark.WithParserOptions(
		parser.WithInlineParsers(util.Prioritized(wikiLinks{}, 150)),
		parser.WithASTTransformers(util.Prioritized(localLinks{}, 500))),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(htmlAsText{}, 100))),
)

// Render turns a note's text into safe HTML. Links between notes become
// "#/path" links that the page opens itself.
func (v *Vault) Render(from, body string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	pc := parser.NewContext()
	pc.Set(keyResolve, resolver(v.resolve))
	pc.Set(keyFrom, from)
	var out bytes.Buffer
	if err := markdown.Convert([]byte(body), &out, parser.WithContext(pc)); err != nil {
		return "<p>This note could not be shown.</p>"
	}
	return out.String()
}

// findNote resolves the target of a [[wiki link]]: a file name, or a path.
func (v *Vault) findNote(target string) (string, bool) {
	target = strings.TrimPrefix(target, "/")
	want := lowerCase(norm.NFC.String(target))
	if !isNote(want) {
		want += ".md"
	}
	best := ""
	for _, p := range v.byName[nameKey(path.Base(target))] {
		have := v.notes[p].lower
		if have == want {
			return p, true
		}
		fits := !strings.Contains(target, "/") || strings.HasSuffix(have, "/"+want)
		if fits && (best == "" || len(p) < len(best)) {
			best = p
		}
	}
	return best, best != ""
}

// findPath resolves the exact path of an ordinary markdown link.
func (v *Vault) findPath(p string) (string, bool) {
	if _, ok := v.notes[p]; ok {
		return p, true
	}
	want := lowerCase(norm.NFC.String(p))
	for _, q := range v.byName[nameKey(path.Base(p))] {
		if v.notes[q].lower == want {
			return q, true
		}
	}
	return "", false
}

func pointAt(l *ast.Link, p string, found bool) {
	if !found {
		l.Destination = []byte("#")
		l.SetAttributeString("class", []byte("missing"))
		return
	}
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	l.Destination = []byte("#/" + strings.Join(parts, "/"))
}

func plain(s string) ast.Node {
	n := ast.NewString([]byte(s))
	n.SetRaw(true)
	return n
}

// wikiLinks reads [[Note]], [[Note|shown text]] and ![[picture.png]].
type wikiLinks struct{}

func (wikiLinks) Trigger() []byte { return []byte{'[', '!'} }

func (wikiLinks) Parse(_ ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()
	embed := bytes.HasPrefix(line, []byte("!"))
	rest, ok := bytes.CutPrefix(bytes.TrimPrefix(line, []byte("!")), []byte("[["))
	if !ok {
		return nil
	}
	inside, _, ok := bytes.Cut(rest, []byte("]]"))
	if !ok || len(inside) == 0 {
		return nil
	}
	block.Advance(len(line) - len(rest) + len(inside) + 2)
	target, shown, aliased := strings.Cut(string(inside), "|")
	target = strings.TrimSpace(strings.TrimSuffix(target, `\`)) // "\|" inside a table
	if !aliased {
		shown = target
	}
	if embed && !isNote(target) && path.Ext(target) != "" {
		return plain("[picture: " + target + "]")
	}
	name, _, _ := strings.Cut(target, "#")
	if name == "" { // a heading in this same note
		return plain(strings.TrimPrefix(shown, "#"))
	}
	if otherFile.MatchString(name) {
		return plain(strings.TrimSpace(shown))
	}
	link := ast.NewLink()
	p, found := pc.Get(keyResolve).(resolver)(ref{name, true})
	pointAt(link, p, found)
	link.AppendChild(link, plain(strings.TrimSpace(shown)))
	return link
}

// localLinks points ordinary links at notes, opens web links outside the app
// and replaces pictures with their description.
type localLinks struct{}

func (localLinks) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	resolve, from := pc.Get(keyResolve).(resolver), pc.Get(keyFrom).(string)
	var links []*ast.Link
	var images []*ast.Image
	var bare []*ast.AutoLink
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := n.(type) {
			case *ast.Link:
				links = append(links, n)
			case *ast.Image:
				images = append(images, n)
			case *ast.AutoLink:
				bare = append(bare, n)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, l := range links {
		dest := string(l.Destination)
		if strings.HasPrefix(dest, "#/") || dest == "#" { // set by wikiLinks
			continue
		}
		u, err := url.Parse(dest)
		switch {
		case err == nil && opensOutside(u):
			outside(l)
		case err == nil && u.Scheme == "" && u.Host == "" && isNote(u.Path):
			p, found := resolve(ref{path.Join(path.Dir(from), u.Path), false})
			pointAt(l, p, found)
		default: // nothing this app can open, so keep only the words
			for c := l.FirstChild(); c != nil; {
				next := c.NextSibling()
				l.Parent().InsertBefore(l.Parent(), l, c)
				c = next
			}
			l.Parent().RemoveChild(l.Parent(), l)
		}
	}
	for _, a := range bare { // such as <https://example.com>
		u, err := url.Parse(string(a.URL(reader.Source())))
		if a.AutoLinkType == ast.AutoLinkEmail || err == nil && opensOutside(u) {
			outside(a)
		} else {
			a.Parent().ReplaceChild(a.Parent(), a, plain(string(a.Label(reader.Source()))))
		}
	}
	for _, i := range images {
		label := string(i.Text(reader.Source())) //nolint:staticcheck // short and enough here
		if label == "" {
			label = path.Base(string(i.Destination))
		}
		i.Parent().ReplaceChild(i.Parent(), i, plain("[picture: "+label+"]"))
	}
}

// opensOutside keeps a note from starting other programs, which links such as
// "ms-settings:" or "file:" could do.
func opensOutside(u *url.URL) bool {
	return u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto"
}

func outside(n ast.Node) {
	n.SetAttributeString("target", []byte("_blank"))
	n.SetAttributeString("rel", []byte("noreferrer"))
}

// htmlAsText shows HTML in a note as plain text: it never runs, and no part of
// the note goes missing.
type htmlAsText struct{}

func (htmlAsText) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindRawHTML, func(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			s := node.(*ast.RawHTML).Segments
			for i := range s.Len() {
				seg := s.At(i)
				if t := strings.ReplaceAll(string(seg.Value(src)), " ", ""); t == "<br>" || t == "<br/>" {
					w.WriteString("<br>")
				} else {
					html.DefaultWriter.RawWrite(w, seg.Value(src))
				}
			}
		}
		return ast.WalkSkipChildren, nil
	})
	r.Register(ast.KindHTMLBlock, func(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		b := node.(*ast.HTMLBlock)
		w.WriteString("<pre class=\"html\">")
		for i := range b.Lines().Len() {
			seg := b.Lines().At(i)
			html.DefaultWriter.RawWrite(w, seg.Value(src))
		}
		if b.HasClosure() {
			html.DefaultWriter.RawWrite(w, b.ClosureLine.Value(src))
		}
		w.WriteString("</pre>\n")
		return ast.WalkContinue, nil
	})
}
