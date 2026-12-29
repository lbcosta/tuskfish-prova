// Package app is a small expense tracker.
package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Expense is one entry. Cents avoids rounding errors.
type Expense struct {
	Description string `json:"description"`
	Cents       int    `json:"cents"`
}

// Server serves the page and keeps the expenses in a file.
type Server struct {
	mu       sync.Mutex
	path     string
	expenses []Expense
	mux      *http.ServeMux
}

// NewServer loads the file, if there is one.
func NewServer(path string) (*Server, error) {
	s := &Server{path: path, mux: http.NewServeMux()}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &s.expenses)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	s.mux.HandleFunc("GET /{$}", s.home)
	s.mux.HandleFunc("POST /expenses", s.add)
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func (s *Server) home(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=pt-BR><title>Gastos</title><h1>Gastos</h1><ul>")
	for _, e := range s.expenses {
		total += e.Cents
		_, _ = fmt.Fprintf(&b, "<li>%s: %s</li>", html.EscapeString(e.Description), money(e.Cents))
	}
	_, _ = fmt.Fprintf(&b, "</ul><p>Total: %s</p>", money(total))
	b.WriteString(`<form method=post action=/expenses><label>Descrição <input name=description></label><label>Valor <input name=value></label><button>Salvar</button></form>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) add(w http.ResponseWriter, r *http.Request) {
	description := strings.TrimSpace(r.FormValue("description"))
	if description == "" {
		http.Error(w, "informe a descrição", http.StatusUnprocessableEntity)
		return
	}
	cents, err := parse(r.FormValue("value"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.save(append(s.expenses, Expense{description, cents})); err != nil {
		http.Error(w, "não consegui salvar", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// save keeps the old list if the file cannot be written.
func (s *Server) save(list []Expense) error {
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path, b, 0o600); err != nil {
		return err
	}
	s.expenses = list
	return nil
}

func parse(text string) (int, error) {
	v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(text), ",", ".", 1), 64)
	if err != nil || v <= 0 || v > 1e9 {
		return 0, errors.New("valor inválido")
	}
	return int(v*100 + 0.5), nil
}

func money(cents int) string { return fmt.Sprintf("R$ %d,%02d", cents/100, cents%100) }
