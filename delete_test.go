package app

import (
	"bytes"
	"errors"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteRefusesExpenseThatIsNotInTheList(t *testing.T) {
	s, err := NewServer(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})
	w := post(t, s, "/expenses/delete", url.Values{"id": {"unknown"}})
	if w.Code != 422 || strings.TrimSpace(w.Body.String()) != "este gasto não está mais na lista" {
		t.Error(w.Code, w.Body)
	}
	if !strings.Contains(page(s), "Total: R$ 7,50") {
		t.Error(page(s))
	}
}

// It replaces the output of the log, so it must not run in parallel.
func TestFailedSaveLogsTheCauseWithoutTheExpense(t *testing.T) {
	s, err := NewServer(filepath.Join(t.TempDir(), "missing", "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	output := log.Writer()
	t.Cleanup(func() { log.SetOutput(output) })
	log.SetOutput(&logged)

	w := post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})

	if w.Code != 500 || strings.TrimSpace(w.Body.String()) != "não consegui salvar" {
		t.Error(w.Code, w.Body)
	}
	if !strings.Contains(logged.String(), "no such file or directory") || strings.Contains(logged.String(), "Pão") {
		t.Errorf("log = %q", logged.String())
	}
}

// The application never writes such a file: something else changed it.
func TestStartRefusesFileWithRepeatedIdentifier(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	saved := `[{"id":"a","description":"Pão","cents":750},{"id":"a","description":"Café","cents":500}]`
	if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := NewServer(path)

	if err == nil || strings.Contains(err.Error(), "Pão") || strings.Contains(err.Error(), "Café") {
		t.Errorf("error = %v", err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != saved {
		t.Errorf("file = %q, %v", got, readErr)
	}
}

// An interrupted write leaves this file, which may hold a deleted expense.
func TestStartDeletesLeftoverOfInterruptedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path+".tmp", []byte(`[{"description":"Pão"`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewServer(path); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path + ".tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the leftover is still there: %v", err)
	}
}
