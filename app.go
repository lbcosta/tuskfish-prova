// Package app is a small expense tracker.
package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Expense is one entry. Cents avoids rounding errors.
type Expense struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Cents       int    `json:"cents"`
}

// Server serves the page and keeps the expenses in a file.
type Server struct {
	mu       sync.Mutex
	path     string
	expenses []Expense
	last     *deletion // nil when there is nothing to undo
	mux      *http.ServeMux
}

// deletion is what undoing needs. It lives only in memory.
type deletion struct {
	expense  Expense
	position int
}

// state is where an expense is. It is derived, never stored.
type state int

const (
	listed  state = iota // in the list
	deleted              // deleted, undo available
	gone                 // never added, or deleted for good
)

type event int

const (
	adding event = iota
	deleting
	undoing
	deletingAnother
	closing
)

// transitions has every state change of an expense. An event that a request
// can ask for in the wrong state has the message that refuses it.
var transitions = map[event]struct {
	from, to state
	refusal  string
}{
	adding:          {from: gone, to: listed},
	deleting:        {from: listed, to: deleted, refusal: "este gasto não está mais na lista"},
	undoing:         {from: deleted, to: listed, refusal: "não dá mais para desfazer esta exclusão"},
	deletingAnother: {from: deleted, to: gone},
	closing:         {from: deleted, to: gone},
}

// NewServer loads the file, if there is one.
func NewServer(path string) (*Server, error) {
	s := &Server{path: path, mux: http.NewServeMux()}
	expenses, err := load(path)
	if err != nil {
		return nil, err
	}
	s.expenses = expenses
	s.mux.HandleFunc("GET /{$}", s.home)
	s.mux.HandleFunc("POST /expenses", s.add)
	s.mux.Handle("POST /expenses/delete", sameSite(s.remove))
	s.mux.Handle("POST /expenses/undo", sameSite(s.undo))
	return s, nil
}

// sameSite refuses a request from another site before the handler sees it.
func sameSite(h http.HandlerFunc) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "pedido recusado: veio de outro site", http.StatusForbidden)
	}))
	return protection.Handler(h)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func (s *Server) home(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=pt-BR><title>Gastos</title><h1>Gastos</h1>")
	if s.last != nil {
		e := s.last.expense
		_, _ = fmt.Fprintf(&b, "<p>Gasto excluído: %s: %s</p>", html.EscapeString(e.Description), money(e.Cents))
		writeButton(&b, "/expenses/undo", e.ID, "Desfazer")
	}
	b.WriteString("<ul>")
	for _, e := range s.expenses {
		total += e.Cents
		_, _ = fmt.Fprintf(&b, "<li>%s: %s", html.EscapeString(e.Description), money(e.Cents))
		writeButton(&b, "/expenses/delete", e.ID, "Excluir")
		b.WriteString("</li>")
	}
	_, _ = fmt.Fprintf(&b, "</ul><p>Total: %s</p>", money(total))
	b.WriteString(`<form method=post action=/expenses><label>Descrição <input name=description></label><label>Valor <input name=value></label><button>Salvar</button></form>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

// writeButton writes a button that sends the identifier of an expense.
func writeButton(b *strings.Builder, action, id, label string) {
	_, _ = fmt.Fprintf(b, `<form method=post action=%s><input type=hidden name=id value="%s"><button>%s</button></form>`, action, html.EscapeString(id), label)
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
	if err := s.save(append(s.expenses, Expense{ID: rand.Text(), Description: description, Cents: cents})); err != nil {
		saveFailed(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := transitions[deleting]; s.stateOf(id) != t.from {
		http.Error(w, t.refusal, http.StatusUnprocessableEntity)
		return
	}
	i := s.indexOf(id)
	last := &deletion{expense: s.expenses[i], position: i}
	if err := s.save(slices.Delete(slices.Clone(s.expenses), i, i+1)); err != nil {
		saveFailed(w, err)
		return
	}
	s.last = last
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) undo(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := transitions[undoing]; s.stateOf(id) != t.from {
		http.Error(w, t.refusal, http.StatusUnprocessableEntity)
		return
	}
	// Only adding can happen after the deletion that is kept, and it appends,
	// so the position is still inside the list.
	if err := s.save(slices.Insert(slices.Clone(s.expenses), s.last.position, s.last.expense)); err != nil {
		saveFailed(w, err)
		return
	}
	s.last = nil
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// indexOf gives the position of the expense in the list, or -1.
func (s *Server) indexOf(id string) int {
	return slices.IndexFunc(s.expenses, func(e Expense) bool { return e.ID == id })
}

func (s *Server) stateOf(id string) state {
	switch {
	case s.indexOf(id) >= 0:
		return listed
	case s.last != nil && s.last.expense.ID == id:
		return deleted
	default:
		return gone
	}
}

// saveFailed tells the person that nothing was saved and logs the cause.
func saveFailed(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "não consegui salvar", http.StatusInternalServerError)
}

// save keeps the old list if the file cannot be written.
func (s *Server) save(list []Expense) error {
	if err := write(s.path, list); err != nil {
		return err
	}
	s.expenses = list
	return nil
}

// valuePattern is the accepted format: reais and, optionally, one or two digits
// of cents after a comma or a dot.
var valuePattern = regexp.MustCompile(`^([0-9]+)(?:[,.]([0-9]{1,2}))?$`)

// maxCents is R$ 1000000000,00. It does not fit a 32-bit int, so the build
// fails there instead of storing a wrong value.
const maxCents = 100_000_000_000

var errInvalidValue = errors.New("valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00")

// parse reads a value as text, never through a float, and gives it in cents.
func parse(text string) (int, error) {
	parts := valuePattern.FindStringSubmatch(strings.TrimSpace(text))
	if parts == nil {
		return 0, errInvalidValue
	}
	// The error of Atoi is dropped from the answer on purpose: it repeats what
	// the person typed, and the only cause left is a number above the limit.
	cents, err := strconv.Atoi(parts[1] + (parts[2] + "00")[:2])
	if err != nil || cents < 1 || cents > maxCents {
		return 0, errInvalidValue
	}
	return cents, nil
}

func money(cents int) string { return fmt.Sprintf("R$ %d,%02d", cents/100, cents%100) }
