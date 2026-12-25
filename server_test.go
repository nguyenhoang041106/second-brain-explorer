package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type client struct {
	t *testing.T
	h http.Handler
}

func (c client) do(method, target, body string, out any) int {
	c.t.Helper()
	r := httptest.NewRequest(method, "http://127.0.0.1:5000"+target, strings.NewReader(body))
	r.Header.Set("X-Explorer", "1")
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if out != nil && w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			c.t.Fatalf("%s: %v", target, err)
		}
	}
	return w.Code
}

func (c client) open(path string) int {
	b, _ := json.Marshal(map[string]string{"path": path})
	return c.do("POST", "/api/open", string(b), nil)
}

// snapshot records every name, time, mode and content hash under dir.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		sum := ""
		if !d.IsDir() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		out[p] = fmt.Sprint(i.ModTime().UnixNano(), i.Mode(), i.Size(), sum)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUsingTheAppLeavesEveryFileUnchanged(t *testing.T) {
	d := t.TempDir()
	if err := os.CopyFS(d, os.DirFS("sample-notes")); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	filepath.WalkDir(d, func(p string, _ fs.DirEntry, _ error) error { return os.Chtimes(p, old, old) })
	before := snapshot(t, d)

	c := client{t, NewServer("127.0.0.1:5000", nil)}
	if code := c.open(d); code != 200 {
		t.Fatal("open", code)
	}
	var notes []NoteInfo
	c.do("GET", "/api/notes", "", &notes)
	if len(notes) != 17 {
		t.Fatalf("%d notes", len(notes))
	}
	for _, n := range notes {
		var got struct{ HTML string }
		if c.do("GET", "/api/note?path="+url.QueryEscape(n.Path), "", &got) != 200 || got.HTML == "" {
			t.Errorf("could not show %s", n.Path)
		}
		c.do("GET", "/api/search?q="+url.QueryEscape(n.Title), "", nil)
	}
	if after := snapshot(t, d); !reflect.DeepEqual(before, after) {
		t.Fatal("a file or time changed")
	}
}

// The program may use only these parts of the os package. None of them can
// create, change, rename or delete a file.
func TestSourceHasNoWritingCalls(t *testing.T) {
	allowed := map[string]bool{"DirFS": true, "Stat": true, "Args": true, "Executable": true,
		"UserHomeDir": true, "Getenv": true, "Exit": true}
	files, _ := filepath.Glob("*.go")
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		checked++
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range tree.Imports {
			switch p := strings.Trim(im.Path.Value, `"`); p {
			case "syscall", "unsafe", "io/ioutil", "C":
				t.Errorf("%s imports %s", f, p)
			case "os/exec":
				if f != "browser.go" {
					t.Errorf("%s starts programs", f)
				}
			}
			if im.Name != nil && strings.Trim(im.Path.Value, `"`) == "os" {
				t.Errorf("%s renames the os package", f)
			}
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok && id.Name == "os" && !allowed[s.Sel.Name] {
					t.Errorf("%s uses os.%s", f, s.Sel.Name)
				}
			}
			return true
		})
	}
	if checked < 4 {
		t.Fatalf("only %d files checked", checked)
	}
}

func TestOnlyNotesInTheFolderCanBeRead(t *testing.T) {
	d := t.TempDir()
	write(t, d, "in/a.md", "x")
	write(t, d, "secret.md", "x")
	c := client{t, NewServer("127.0.0.1:5000", nil)}
	if code := c.do("GET", "/api/note?path=a.md", "", nil); code != 409 {
		t.Errorf("no folder open: %d", code)
	}
	c.open(filepath.Join(d, "in"))
	for _, p := range []string{"../secret.md", filepath.Join(d, "secret.md"), "nope.md"} {
		if code := c.do("GET", "/api/note?path="+url.QueryEscape(p), "", nil); code != 404 {
			t.Errorf("%s: %d", p, code)
		}
	}
}

func TestOtherWebsitesAreRefused(t *testing.T) {
	h := NewServer("127.0.0.1:5000", nil)
	try := func(host, header string) int {
		r := httptest.NewRequest("GET", "http://"+host+"/api/state", nil)
		if header != "" {
			r.Header.Set("X-Explorer", header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if a, b, c := try("127.0.0.1:5000", "1"), try("evil.example:5000", "1"), try("127.0.0.1:5000", ""); a != 200 || b != 403 || c != 403 {
		t.Fatal(a, b, c)
	}
}

func TestPageCannotReachTheInternet(t *testing.T) {
	r := httptest.NewRequest("GET", "http://127.0.0.1:5000/", nil)
	w := httptest.NewRecorder()
	NewServer("127.0.0.1:5000", nil).ServeHTTP(w, r)
	csp := w.Header().Get("Content-Security-Policy")
	if w.Code != 200 || !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "http") {
		t.Fatal(w.Code, csp)
	}
}

func TestOpenAcceptsAPathCopiedFromWindows(t *testing.T) {
	d := t.TempDir()
	write(t, d, "a.md", "x")
	c := client{t, NewServer("127.0.0.1:5000", nil)}
	if code := c.open("  \"" + d + "\" "); code != 200 {
		t.Errorf("quoted path: %d", code)
	}
	if code := c.open(filepath.Join(d, "none")); code != 400 {
		t.Errorf("missing folder: %d", code)
	}
	var st State
	c.do("GET", "/api/state", "", &st)
	if st.Folder != d {
		t.Errorf("a failed open closed the current folder: %q", st.Folder)
	}
}
