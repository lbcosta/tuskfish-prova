package app

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

// load reads the file, if there is one, and deletes what an interrupted write
// left. Expenses saved by a version without identifiers get theirs, and the
// file is written at once, so that they stay the same after a restart.
func load(path string) ([]Expense, error) {
	list, err := read(path)
	if err != nil {
		return nil, err
	}
	if err := os.Remove(path + ".tmp"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if !identify(list) {
		return list, nil
	}
	return list, write(path, list)
}

// read gives the expenses in the file, none if there is no file. It changes
// nothing.
func read(path string) ([]Expense, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Expense
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	if repeated(list) {
		return nil, errors.New("two expenses have the same identifier")
	}
	return list, nil
}

// repeated tells whether two expenses have the same identifier.
func repeated(list []Expense) bool {
	seen := map[string]bool{}
	for _, e := range list {
		if e.ID != "" && seen[e.ID] {
			return true
		}
		seen[e.ID] = true
	}
	return false
}

// identify gives an identifier to each expense without one, and tells whether
// there was any.
func identify(list []Expense) bool {
	changed := false
	for i := range list {
		if list[i].ID == "" {
			list[i].ID = rand.Text()
			changed = true
		}
	}
	return changed
}

func write(path string, list []Expense) error {
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
