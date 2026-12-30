package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func post(t *testing.T, s http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func page(s http.Handler) string {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	return w.Body.String()
}

func TestAddShowsExpenseAndTotal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := NewServer(path)
	if err != nil {
		t.Fatal(err)
	}
	post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})
	if again, err := NewServer(path); err != nil || !strings.Contains(page(again), "Pão: R$ 7,50") || !strings.Contains(page(again), "Total: R$ 7,50") {
		t.Error(err, page(s))
	}
}

func TestAddRefusesBadInput(t *testing.T) {
	s, err := NewServer(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	if w := post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"abc"}}); w.Code != 422 || strings.TrimSpace(w.Body.String()) != "valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00" {
		t.Error(w.Code, w.Body)
	}
}
