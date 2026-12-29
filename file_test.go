package app

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A write interrupted while the application runs leaves this file.
func TestSaveSucceedsDespiteLeftoverOfInterruptedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := NewServer(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".tmp", []byte(`[{"description":"Café"`), 0o600); err != nil {
		t.Fatal(err)
	}

	w := post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})

	if w.Code != http.StatusSeeOther || !strings.Contains(page(s), "Total: R$ 7,50") {
		t.Error(w.Code, w.Body, page(s))
	}
}

// What stays behind could hold an expense that is deleted later.
func TestFailedSaveLeavesNoTemporaryFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := NewServer(path)
	if err != nil {
		t.Fatal(err)
	}
	// A file cannot be renamed over a folder, so the last step of the save fails.
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	w := post(t, s, "/expenses", url.Values{"description": {"Pão"}, "value": {"7,50"}})

	if w.Code != http.StatusInternalServerError {
		t.Error(w.Code, w.Body)
	}
	if _, err := os.Stat(path + ".tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the temporary file is still there: %v", err)
	}
}
