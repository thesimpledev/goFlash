// Package progress remembers each card's last answer between runs.
package progress

import (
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
func Open(path string) (*Store, error) {
	s := &Store{path: path, sets: map[string]map[string]bool{}}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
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

// Save writes the store to its file through a temporary file, so a failed
// write never damages the previous file.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(fileFormat{Sets: s.sets}, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".progress-*.json")
	if err != nil {
		return err
	}
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if err = errors.Join(writeErr, closeErr); err == nil {
		err = os.Rename(tmp.Name(), s.path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name()) // best effort cleanup; the original error is what matters
	}
	return err
}
