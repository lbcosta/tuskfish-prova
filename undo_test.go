package app

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestUndoRefusesWhenNothingWasDeleted(t *testing.T) {
	s, err := NewServer(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})

	w := post(t, s, "/expenses/undo", url.Values{"id": {"unknown"}})

	if w.Code != 422 || strings.TrimSpace(w.Body.String()) != "não dá mais para desfazer esta exclusão" {
		t.Error(w.Code, w.Body)
	}
	if !strings.Contains(page(s), "Total: R$ 7,50") {
		t.Error(page(s))
	}
}
