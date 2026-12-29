package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// Without the refusal coming first, another site could find out which
// identifiers exist.
func TestOtherSiteIsRefusedBeforeTheExpenseIsLookedUp(t *testing.T) {
	s, err := NewServer(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/expenses/delete", "/expenses/undo"} {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader("id=unknown"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// Sent by browsers, as in the W3C Fetch Metadata specification.
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()

		s.ServeHTTP(w, r)

		if w.Code != 403 || strings.TrimSpace(w.Body.String()) != "pedido recusado: veio de outro site" {
			t.Error(path, w.Code, w.Body)
		}
	}
}
