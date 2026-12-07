// Package progress remembers each card's last answer between runs.
package progress

import (
	"crypto/rand"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/thesimpledev/goFlash/internal/deck"
)

// Store holds the last answer for every card studied, keyed by set file path
// and card front. A Store opened with an empty path is kept in memory only.
type Store struct {
	path string
	sets map[string]map[string]bool
}

type fileFormat struct {
	Sets map[string]map[string]bool `json:"sets"`
}

// Open loads the progress file at path. A missing file gives an empty store.
// All file access happens through an os.Root on the file's folder, so
// nothing outside that folder is ever read or written.
func Open(path string) (*Store, error) {
	s := &Store{path: path, sets: map[string]map[string]bool{}}
	if path == "" {
		return s, nil
	}
	data, err := readInRoot(filepath.Dir(path), filepath.Base(path))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f fileFormat
	if err = json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for set, cards := range f.Sets {
		if cards != nil {
			s.sets[set] = cards
		}
	}
	return s, nil
}

// Record stores the answer to the card with front in set.
func (s *Store) Record(set, front string, right bool) {
	cards, ok := s.sets[set]
	if !ok {
		cards = map[string]bool{}
		s.sets[set] = cards
	}
	cards[front] = right
}

// Status reports whether the card has been answered, and whether its last
// answer was right.
func (s *Store) Status(set, front string) (seen, right bool) {
	right, seen = s.sets[set][front]
	return seen, right
}

// Clear forgets every answer in the given sets.
func (s *Store) Clear(sets ...string) {
	for _, set := range sets {
		delete(s.sets, set)
	}
}

// Counts returns how many of cards have been answered and how many of those
// were last answered wrong.
func (s *Store) Counts(cards []deck.Card) (seen, missed int) {
	for _, c := range cards {
		answered, right := s.Status(c.Set, c.Front)
		if answered {
			seen++
			if !right {
				missed++
			}
		}
	}
	return seen, missed
}

// Save writes the store to its file through a temporary file in the same
// folder, so a failed write never damages the previous file. The folder is
// created private to the user.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(fileFormat{Sets: s.sets}, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }() // folder handle only; the file is closed before rename
	return replaceInRoot(root, filepath.Base(s.path), data)
}

func readInRoot(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }() // read-only handle; closing cannot lose data
	return root.ReadFile(name)
}

// replaceInRoot writes data to a new temporary file inside root, then renames
// it over name.
func replaceInRoot(root *os.Root, name string, data []byte) error {
	tmp := ".progress-" + rand.Text() + ".tmp"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if err = errors.Join(writeErr, closeErr); err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		_ = root.Remove(tmp) // best effort cleanup; the original error is what matters
	}
	return err
}
