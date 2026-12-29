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
	if err := removeIfPresent(path + ".tmp"); err != nil {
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

// removeIfPresent deletes the file, if there is one.
func removeIfPresent(path string) error {
	if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// write replaces the file, never writing over it, so that an interrupted write
// leaves the previous one intact.
func write(path string, list []Expense) error {
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := removeIfPresent(tmp); err != nil {
		return err
	}
	if err := replace(path, tmp, b); err != nil {
		return errors.Join(err, removeIfPresent(tmp))
	}
	return nil
}

// replace puts the content in tmp and only then gives it the name of the file.
func replace(path, tmp string, b []byte) error {
	if err := create(tmp, b); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// create writes a new file that only the owner can read and write, and returns
// after its content is on the disk.
func create(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
