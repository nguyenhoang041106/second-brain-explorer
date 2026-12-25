package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var web embed.FS

// Suggestion is a folder offered on the first screen.
type Suggestion struct{ Label, Path string }

type State struct {
	Folder      string
	Count       int
	Problems    []string
	Suggestions []Suggestion
}

type server struct {
	mu      sync.Mutex
	vault   *Vault
	folder  string
	suggest []Suggestion
	handler http.Handler
	stay    stay
}

const policy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// NewServer serves the page and its data. host is the only address it answers
// to, so another website cannot reach the notes through the browser.
func NewServer(host string, suggest []Suggestion) *server {
	s := &server{suggest: suggest}
	pages, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(pages))
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("POST /api/open", s.open)
	mux.HandleFunc("GET /api/stay", s.stay.serve)
	mux.HandleFunc("GET /api/notes", s.withVault(func(v *Vault, _ *http.Request) (any, int) {
		return v.Notes(), 200
	}))
	mux.HandleFunc("GET /api/search", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		return v.Search(r.URL.Query().Get("q")), 200
	}))
	mux.HandleFunc("GET /api/links", s.withVault(func(v *Vault, _ *http.Request) (any, int) {
		return v.Links(), 200
	}))
	mux.HandleFunc("GET /api/check", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		days, err := strconv.Atoi(r.URL.Query().Get("days"))
		if err != nil || days < 0 {
			days = 90
		}
		return v.Check(time.Now(), days), 200
	}))
	mux.HandleFunc("GET /api/note", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		n, ok := v.Note(r.URL.Query().Get("path"))
		if !ok {
			return "This note is not in the folder any more.", 404
		}
		return map[string]any{"Path": n.Path, "Title": n.Title, "Props": n.Props,
			"Modified": n.Modified, "HTML": v.Render(n.Path, n.Body), "LinkedFrom": v.LinkedFrom(n.Path)}, 200
	}))
	s.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		api := strings.HasPrefix(r.URL.Path, "/api/")
		if r.Host != host || api && r.Header.Get("X-Explorer") != "1" {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

func send(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if code != 200 {
		value = map[string]any{"Error": value}
	}
	json.NewEncoder(w).Encode(value)
}

func (s *server) current() (*Vault, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.vault, s.folder
}

func (s *server) withVault(do func(*Vault, *http.Request) (any, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, _ := s.current()
		if v == nil {
			send(w, http.StatusConflict, "No folder is open yet.")
			return
		}
		v.Refresh()
		value, code := do(v, r)
		send(w, code, value)
	}
}

func (s *server) state(w http.ResponseWriter, _ *http.Request) {
	v, folder := s.current()
	st := State{Folder: folder, Problems: []string{}, Suggestions: s.suggest}
	if v != nil {
		st.Count = len(v.Notes())
		st.Problems = append(st.Problems, v.Problems()...)
	}
	send(w, 200, st)
}

func (s *server) open(w http.ResponseWriter, r *http.Request) {
	var ask struct{ Path string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&ask); err != nil {
		send(w, http.StatusBadRequest, "The folder name could not be read.")
		return
	}
	if err := s.openFolder(ask.Path); err != nil {
		send(w, http.StatusBadRequest, err.Error())
		return
	}
	s.state(w, r)
}

// openFolder accepts a path as Windows copies it, with quotes around it.
func (s *server) openFolder(path string) error {
	path = strings.TrimSpace(strings.Trim(strings.TrimSpace(path), `"`))
	if path != "" {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	v, err := OpenVault(path)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vault, s.folder = v, path
	return nil
}
