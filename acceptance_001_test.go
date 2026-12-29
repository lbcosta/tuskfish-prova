package app

import (
	"bytes"
	"html"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Acceptance tests of specs/001-delete-expense. They use the application as a
// browser does: they read the page and send the forms found in it.

var (
	tagPattern    = regexp.MustCompile(`<[^>]*>`)
	itemPattern   = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	formPattern   = regexp.MustCompile(`(?s)<form.*?</form>`)
	actionPattern = regexp.MustCompile(`^<form[^>]*\saction="?([^\s">]+)`)
	fieldPattern  = regexp.MustCompile(`<input[^>]*\sname="?(\w+)"?\s+value="([^"]*)"`)
)

// button is what a click sends: the form around the button.
type button struct {
	action string
	fields url.Values
}

// start opens the application with the file of expenses in path. Calling it
// again with the same path is a restart.
func start(t *testing.T, path string) *Server {
	t.Helper()
	s, err := NewServer(path)
	if err != nil {
		t.Fatalf("the application did not start: %v", err)
	}
	return s
}

func newPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "data.json")
}

// add enters one expense through the form of the page.
func add(t *testing.T, s http.Handler, description, value string) {
	t.Helper()
	w := post(t, s, "/expenses", url.Values{"description": {description}, "value": {value}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("adding %q answered %d %q, want 303", description, w.Code, w.Body)
	}
}

// textLines gives the text that the person reads, one line for each piece
// between tags. Markup in a description that was not escaped is lost here, as
// it is on the screen.
func textLines(markup string) []string {
	var lines []string
	for _, line := range strings.Split(tagPattern.ReplaceAllString(markup, "\n"), "\n") {
		if line = strings.TrimSpace(html.UnescapeString(line)); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// splitPage separates the page in what is above, inside and below the list.
func splitPage(t *testing.T, markup string) (above, list, below string) {
	t.Helper()
	above, rest, opened := strings.Cut(markup, "<ul>")
	list, below, closed := strings.Cut(rest, "</ul>")
	if !opened || !closed {
		t.Fatalf("the page has no list: %s", markup)
	}
	return above, list, below
}

// checkPage compares the page with the expenses in the list, in order, the
// total and the notice of the deletion. An empty notice means that neither the
// notice nor the button "Desfazer" may appear.
func checkPage(t *testing.T, s http.Handler, wantList []string, wantTotal, wantNotice string) {
	t.Helper()
	markup := page(s)
	above, list, below := splitPage(t, markup)

	var got []string
	for _, item := range itemPattern.FindAllStringSubmatch(list, -1) {
		got = append(got, strings.Join(textLines(formPattern.ReplaceAllString(item[1], "")), " / "))
	}
	if !slices.Equal(got, wantList) {
		t.Errorf("list = %q, want %q", got, wantList)
	}
	if !slices.Contains(textLines(below), wantTotal) {
		t.Errorf("below the list = %q, want the line %q", textLines(below), wantTotal)
	}
	if wantNotice == "" {
		if strings.Contains(markup, "Gasto excluído") || strings.Contains(markup, "Desfazer") {
			t.Errorf("the page offers an undo that is not available: %s", markup)
		}
		return
	}
	if !slices.Contains(textLines(above), wantNotice) {
		t.Errorf("above the list = %q, want the line %q", textLines(above), wantNotice)
	}
	if !slices.Contains(textLines(above), "Desfazer") {
		t.Errorf("above the list = %q, want the button \"Desfazer\"", textLines(above))
	}
}

// findButton gives the button with this label in a part of the page.
func findButton(t *testing.T, markup, label string) button {
	t.Helper()
	for _, form := range formPattern.FindAllString(markup, -1) {
		if !slices.Contains(textLines(form), label) {
			continue
		}
		action := actionPattern.FindStringSubmatch(form)
		if action == nil {
			t.Fatalf("the form of the button %q has no action: %s", label, form)
		}
		b := button{action: action[1], fields: url.Values{}}
		for _, field := range fieldPattern.FindAllStringSubmatch(form, -1) {
			b.fields.Add(field[1], html.UnescapeString(field[2]))
		}
		return b
	}
	t.Fatalf("there is no button %q in: %s", label, markup)
	return button{}
}

// deleteButton gives the button "Excluir" of the expense in this position of
// the page. The first position is 1.
func deleteButton(t *testing.T, markup string, position int) button {
	t.Helper()
	_, list, _ := splitPage(t, markup)
	items := itemPattern.FindAllString(list, -1)
	if len(items) < position {
		t.Fatalf("the list has %d expenses, want at least %d", len(items), position)
	}
	return findButton(t, items[position-1], "Excluir")
}

// undoButton gives the button "Desfazer" above the list.
func undoButton(t *testing.T, markup string) button {
	t.Helper()
	above, _, _ := splitPage(t, markup)
	return findButton(t, above, "Desfazer")
}

// click sends the form of the button, with extra headers if there are any.
func click(s http.Handler, b button, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, b.action, strings.NewReader(b.fields.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

// clickAccepted clicks and expects to be sent back to the list.
func clickAccepted(t *testing.T, s http.Handler, b button) {
	t.Helper()
	w := click(s, b, nil)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("POST %s answered %d to %q with %q, want 303 to \"/\"", b.action, w.Code, w.Header().Get("Location"), w.Body)
	}
}

// checkRefusal expects an answer with this status and only this message.
func checkRefusal(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()
	if got := strings.TrimSpace(w.Body.String()); w.Code != wantStatus || got != wantMessage {
		t.Errorf("answer = %d %q, want %d %q", w.Code, got, wantStatus, wantMessage)
	}
}

func TestF001AC01DeletesExpenseSavedByPreviousVersion(t *testing.T) {
	path := newPath(t)
	// The format of the previous version: no identifiers.
	saved := `[{"description":"Pão","cents":750},{"description":"Café","cents":500}]`
	if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	s := start(t, path)
	checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00"}, "Total: R$ 12,50", "")

	clickAccepted(t, s, deleteButton(t, page(s), 1))

	checkPage(t, s, []string{"Café: R$ 5,00"}, "Total: R$ 5,00", "Gasto excluído: Pão: R$ 7,50")
	checkPage(t, start(t, path), []string{"Café: R$ 5,00"}, "Total: R$ 5,00", "")
}

func TestF001AC02DeletesOnlyTheClickedOneOfEqualExpenses(t *testing.T) {
	for _, tc := range []struct {
		name            string
		previousVersion bool
		restart         bool
	}{
		{name: "same run"},
		{name: "restart before the click", restart: true},
		{name: "file of the previous version", previousVersion: true},
		{name: "file of the previous version and restart before the click", previousVersion: true, restart: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := newPath(t)
			if tc.previousVersion {
				saved := `[{"description":"Pão","cents":750},{"description":"Café","cents":500},{"description":"Pão","cents":750}]`
				if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			s := start(t, path)
			if !tc.previousVersion {
				add(t, s, "Pão", "7,50")
				add(t, s, "Café", "5,00")
				add(t, s, "Pão", "7,50")
			}
			last := deleteButton(t, page(s), 3)
			if tc.restart {
				s = start(t, path)
			}

			clickAccepted(t, s, last)

			checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00"}, "Total: R$ 12,50", "Gasto excluído: Pão: R$ 7,50")
		})
	}
}

func TestF001AC03RefusesToDeleteExpenseAlreadyDeletedInAnotherTab(t *testing.T) {
	s := start(t, newPath(t))
	add(t, s, "Pão", "7,50")
	add(t, s, "Café", "5,00")
	firstTab, secondTab := page(s), page(s)
	clickAccepted(t, s, deleteButton(t, firstTab, 1))

	w := click(s, deleteButton(t, secondTab, 1), nil)

	checkRefusal(t, w, 422, "este gasto não está mais na lista")
	checkPage(t, s, []string{"Café: R$ 5,00"}, "Total: R$ 5,00", "Gasto excluído: Pão: R$ 7,50")

	clickAccepted(t, s, undoButton(t, page(s)))
	checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00"}, "Total: R$ 12,50", "")
}

func TestF001AC04UndoReturnsExpenseToItsPosition(t *testing.T) {
	path := newPath(t)
	s := start(t, path)
	add(t, s, "Pão", "7,50")
	add(t, s, "Café", "5,00")
	add(t, s, "Leite", "6,00")
	clickAccepted(t, s, deleteButton(t, page(s), 2))
	add(t, s, "Suco", "8,00")
	checkPage(t, s, []string{"Pão: R$ 7,50", "Leite: R$ 6,00", "Suco: R$ 8,00"}, "Total: R$ 21,50", "Gasto excluído: Café: R$ 5,00")

	clickAccepted(t, s, undoButton(t, page(s)))

	want := []string{"Pão: R$ 7,50", "Café: R$ 5,00", "Leite: R$ 6,00", "Suco: R$ 8,00"}
	checkPage(t, s, want, "Total: R$ 26,50", "")
	checkPage(t, start(t, path), want, "Total: R$ 26,50", "")
}

func TestF001AC05RefusesUndoThatIsNoLongerAvailable(t *testing.T) {
	const refusal = "não dá mais para desfazer esta exclusão"

	// open deletes "Pão" and gives the button "Desfazer" of the page that
	// offers to undo it.
	open := func(t *testing.T, path string) (*Server, button) {
		t.Helper()
		s := start(t, path)
		add(t, s, "Pão", "7,50")
		add(t, s, "Café", "5,00")
		add(t, s, "Leite", "6,00")
		clickAccepted(t, s, deleteButton(t, page(s), 1))
		return s, undoButton(t, page(s))
	}

	t.Run("a: another expense was deleted", func(t *testing.T) {
		s, stale := open(t, newPath(t))
		clickAccepted(t, s, deleteButton(t, page(s), 1))

		checkRefusal(t, click(s, stale, nil), 422, refusal)

		checkPage(t, s, []string{"Leite: R$ 6,00"}, "Total: R$ 6,00", "Gasto excluído: Café: R$ 5,00")
		clickAccepted(t, s, undoButton(t, page(s)))
		checkPage(t, s, []string{"Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 11,00", "")
	})

	t.Run("b: the deletion was already undone", func(t *testing.T) {
		s, stale := open(t, newPath(t))
		clickAccepted(t, s, undoButton(t, page(s)))

		checkRefusal(t, click(s, stale, nil), 422, refusal)

		checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 18,50", "")
	})

	t.Run("c: the application restarted", func(t *testing.T) {
		path := newPath(t)
		_, stale := open(t, path)
		s := start(t, path)
		checkPage(t, s, []string{"Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 11,00", "")

		checkRefusal(t, click(s, stale, nil), 422, refusal)

		checkPage(t, s, []string{"Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 11,00", "")
	})
}

func TestF001AC06DeletingTheOnlyExpenseLeavesAnEmptyList(t *testing.T) {
	path := newPath(t)
	s := start(t, path)
	add(t, s, "Pão", "7,50")

	clickAccepted(t, s, deleteButton(t, page(s), 1))

	checkPage(t, s, nil, "Total: R$ 0,00", "Gasto excluído: Pão: R$ 7,50")
	checkPage(t, start(t, path), nil, "Total: R$ 0,00", "")
}

// CON-07. The page cannot show what is left on the disk, so this test reads
// the folder.
func TestF001AC06DeletedExpenseDoesNotStayStoredAfterRestart(t *testing.T) {
	path := newPath(t)
	s := start(t, path)
	add(t, s, "Leite", "6,00")
	clickAccepted(t, s, deleteButton(t, page(s), 1))
	start(t, path)

	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(filepath.Dir(path), file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(content, []byte("Leite")) {
			t.Errorf("%s still has the deleted expense: %s", file.Name(), content)
		}
	}
}

// It replaces the output of the log, so it must not run in parallel.
func TestF001AC07FailedSaveChangesNothingAndLogsTheCause(t *testing.T) {
	for _, tc := range []struct {
		name string
		find func(t *testing.T, markup string) button
	}{
		{"Excluir", func(t *testing.T, markup string) button { return deleteButton(t, markup, 1) }},
		{"Desfazer", undoButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folder := filepath.Join(t.TempDir(), "expenses")
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(folder, "data.json")
			s := start(t, path)
			add(t, s, "Pão", "7,50")
			add(t, s, "Café", "5,00")
			add(t, s, "Leite", "6,00")
			clickAccepted(t, s, deleteButton(t, page(s), 2))
			clicked := tc.find(t, page(s))

			var logged bytes.Buffer
			output, flags := log.Writer(), log.Flags()
			t.Cleanup(func() {
				log.SetOutput(output)
				log.SetFlags(flags)
			})
			log.SetOutput(&logged)
			log.SetFlags(0) // the digits of the time could look like a value

			// Without its folder, the file cannot be written, not even by root.
			away := folder + "-away"
			if err := os.Rename(folder, away); err != nil {
				t.Fatal(err)
			}
			w := click(s, clicked, nil)

			checkRefusal(t, w, 500, "não consegui salvar")
			checkPage(t, s, []string{"Pão: R$ 7,50", "Leite: R$ 6,00"}, "Total: R$ 13,50", "Gasto excluído: Café: R$ 5,00")

			if !strings.Contains(logged.String(), "no such file or directory") {
				t.Errorf("log = %q, want the cause \"no such file or directory\"", logged.String())
			}
			// The random name of the temporary folder can look like a value.
			withoutPaths := regexp.MustCompile(regexp.QuoteMeta(folder)+`\S*`).ReplaceAllString(logged.String(), "")
			for _, private := range []string{"Pão", "Café", "Leite", "7,50", "5,00", "6,00", "750", "500", "600"} {
				if strings.Contains(withoutPaths, private) {
					t.Errorf("log = %q, must not have %q", logged.String(), private)
				}
			}

			if err := os.Rename(away, folder); err != nil {
				t.Fatal(err)
			}
			checkPage(t, start(t, path), []string{"Pão: R$ 7,50", "Leite: R$ 6,00"}, "Total: R$ 13,50", "")
			clickAccepted(t, s, undoButton(t, page(s)))
			checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 18,50", "")
		})
	}
}

// CON-09. A save that is interrupted cannot damage the saved expenses if it
// never writes over them. A hard link made before the click keeps showing the
// old file only when the save replaced the file instead of rewriting it.
func TestF001AC07SaveNeverWritesOverTheSavedExpenses(t *testing.T) {
	for _, tc := range []struct {
		name      string
		find      func(t *testing.T, markup string) button
		wantAfter []string
		wantTotal string
	}{
		{"Excluir", func(t *testing.T, markup string) button { return deleteButton(t, markup, 1) }, []string{"Leite: R$ 6,00"}, "Total: R$ 6,00"},
		{"Desfazer", undoButton, []string{"Pão: R$ 7,50", "Café: R$ 5,00", "Leite: R$ 6,00"}, "Total: R$ 18,50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := newPath(t)
			s := start(t, path)
			add(t, s, "Pão", "7,50")
			add(t, s, "Café", "5,00")
			add(t, s, "Leite", "6,00")
			clickAccepted(t, s, deleteButton(t, page(s), 2))
			clicked := tc.find(t, page(s))
			before := filepath.Join(t.TempDir(), "before.json")
			if err := os.Link(path, before); err != nil {
				t.Fatal(err)
			}

			clickAccepted(t, s, clicked)

			checkPage(t, start(t, before), []string{"Pão: R$ 7,50", "Leite: R$ 6,00"}, "Total: R$ 13,50", "")
			checkPage(t, start(t, path), tc.wantAfter, tc.wantTotal, "")

			files, err := os.ReadDir(filepath.Dir(path))
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 1 {
				t.Errorf("the folder has %v, want only the file of expenses", files)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0o600 {
				t.Errorf("mode of the file = %o, want 600", info.Mode().Perm())
			}
		})
	}
}

func TestF001AC08RefusesDeletionAndUndoFromAnotherSite(t *testing.T) {
	// What browsers send with a form of another site: Sec-Fetch-Site as in the
	// W3C Fetch Metadata specification, and Origin as in RFC 6454 for the
	// browsers without it. The host of httptest requests is example.com.
	origins := []struct {
		name    string
		headers map[string]string
	}{
		{"Sec-Fetch-Site", map[string]string{"Sec-Fetch-Site": "cross-site"}},
		{"Origin", map[string]string{"Origin": "http://other.example"}},
	}
	for _, tc := range []struct {
		name string
		find func(t *testing.T, markup string) button
	}{
		{"delete", func(t *testing.T, markup string) button { return deleteButton(t, markup, 1) }},
		{"undo", undoButton},
	} {
		for _, origin := range origins {
			t.Run(tc.name+" with "+origin.name, func(t *testing.T) {
				s := start(t, newPath(t))
				add(t, s, "Pão", "7,50")
				add(t, s, "Café", "5,00")
				clickAccepted(t, s, deleteButton(t, page(s), 2))

				w := click(s, tc.find(t, page(s)), origin.headers)

				checkRefusal(t, w, 403, "pedido recusado: veio de outro site")
				checkPage(t, s, []string{"Pão: R$ 7,50"}, "Total: R$ 7,50", "Gasto excluído: Café: R$ 5,00")

				// The same click from the page of the application still works.
				own := map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://example.com"}
				if w := click(s, undoButton(t, page(s)), own); w.Code != http.StatusSeeOther {
					t.Errorf("undo from the application answered %d %q, want 303", w.Code, w.Body)
				}
				checkPage(t, s, []string{"Pão: R$ 7,50", "Café: R$ 5,00"}, "Total: R$ 12,50", "")
			})
		}
	}
}

func TestF001AC09NoticeShowsDescriptionAsTyped(t *testing.T) {
	s := start(t, newPath(t))
	add(t, s, "<b>Pão</b>", "7,50")

	clickAccepted(t, s, deleteButton(t, page(s), 1))

	checkPage(t, s, nil, "Total: R$ 0,00", "Gasto excluído: <b>Pão</b>: R$ 7,50")
	if markup := page(s); strings.Contains(markup, "<b>") {
		t.Errorf("the description became markup: %s", markup)
	}
}
