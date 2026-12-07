// Package deck loads flash card sets and groups of sets from JSON files.
package deck

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Errors reported for invalid card files.
var (
	ErrBothKinds    = errors.New("file has both cards and sets")
	ErrNoKind       = errors.New("file has neither cards nor sets")
	ErrEmptySet     = errors.New("set has no cards")
	ErrEmptyGroup   = errors.New("group links no sets")
	ErrMissingTitle = errors.New("missing title")
	ErrEmptyCard    = errors.New("card has an empty front or back")
	ErrNotSet       = errors.New("file is a group, not a set")
	ErrNotGroup     = errors.New("file is a set, not a group")
	ErrNestedGroup  = errors.New("group links another group")
	ErrBadLink      = errors.New("bad link")
)

// Card is one flash card.
type Card struct {
	Front string `json:"front"`
	Back  string `json:"back"`
	// Set is the path of the set file the card was loaded from.
	Set string `json:"-"`
}

// Set is a titled list of cards.
type Set struct {
	Title string
	Cards []Card
}

// Member is one set linked from a group.
type Member struct {
	Path  string
	Title string
}

// Group is a titled list of linked sets.
type Group struct {
	Title   string
	Members []Member
}

// Kind tells a set file from a group file.
type Kind int

// Kinds of card file.
const (
	KindSet Kind = iota
	KindGroup
)

// Entry is one top-level card file as shown in the picker. An entry with a
// non-nil Err cannot be studied, and its Title is the file name.
type Entry struct {
	Path  string
	Title string
	Kind  Kind
	Err   error
}

type cardFile struct {
	Title string   `json:"title"`
	Cards []Card   `json:"cards"`
	Sets  []string `json:"sets"`
}

func (f cardFile) kind() (Kind, error) {
	switch {
	case f.Cards != nil && f.Sets != nil:
		return 0, ErrBothKinds
	case f.Cards != nil:
		return KindSet, nil
	case f.Sets != nil:
		return KindGroup, nil
	default:
		return 0, ErrNoKind
	}
}

func readFile(fsys fs.FS, name string) (cardFile, Kind, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return cardFile{}, 0, err
	}
	var f cardFile
	if err = json.Unmarshal(data, &f, json.RejectUnknownMembers(true)); err != nil {
		return cardFile{}, 0, err
	}
	if strings.TrimSpace(f.Title) == "" {
		return cardFile{}, 0, ErrMissingTitle
	}
	kind, err := f.kind()
	if err != nil {
		return cardFile{}, 0, err
	}
	return f, kind, nil
}

func validateCards(cards []Card) error {
	if len(cards) == 0 {
		return ErrEmptySet
	}
	for i, c := range cards {
		if strings.TrimSpace(c.Front) == "" || strings.TrimSpace(c.Back) == "" {
			return fmt.Errorf("card %d: %w", i+1, ErrEmptyCard)
		}
	}
	return nil
}

// LoadSet reads the set file at name.
func LoadSet(fsys fs.FS, name string) (Set, error) {
	f, kind, err := readFile(fsys, name)
	if err == nil && kind != KindSet {
		err = ErrNotSet
	}
	if err == nil {
		err = validateCards(f.Cards)
	}
	if err != nil {
		return Set{}, fmt.Errorf("%s: %w", name, err)
	}
	for i := range f.Cards {
		f.Cards[i].Set = name
	}
	return Set{Title: f.Title, Cards: f.Cards}, nil
}

// LoadGroup reads the group file at name and checks every linked set.
func LoadGroup(fsys fs.FS, name string) (Group, error) {
	f, kind, err := readFile(fsys, name)
	if err == nil && kind != KindGroup {
		err = ErrNotGroup
	}
	if err == nil && len(f.Sets) == 0 {
		err = ErrEmptyGroup
	}
	if err != nil {
		return Group{}, fmt.Errorf("%s: %w", name, err)
	}
	members := make([]Member, 0, len(f.Sets))
	for _, link := range f.Sets {
		member, linkErr := loadMember(fsys, path.Dir(name), link)
		if linkErr != nil {
			return Group{}, fmt.Errorf("%s: %w", name, linkErr)
		}
		members = append(members, member)
	}
	return Group{Title: f.Title, Members: members}, nil
}

func loadMember(fsys fs.FS, dir, link string) (Member, error) {
	target := path.Join(dir, link)
	if !fs.ValidPath(target) {
		return Member{}, fmt.Errorf("%w: %s", ErrBadLink, link)
	}
	f, kind, err := readFile(fsys, target)
	if errors.Is(err, fs.ErrNotExist) {
		return Member{}, fmt.Errorf("%w: %s not found", ErrBadLink, link)
	}
	if err == nil && kind == KindGroup {
		err = ErrNestedGroup
	}
	if err == nil {
		err = validateCards(f.Cards)
	}
	if err != nil {
		return Member{}, fmt.Errorf("%s: %w", link, err)
	}
	return Member{Path: target, Title: f.Title}, nil
}

// List returns the top-level JSON files of fsys, sorted by name. A folder
// that cannot be read lists nothing.
func List(fsys fs.FS) []Entry {
	dirEntries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil
	}
	entries := make([]Entry, 0, len(dirEntries))
	for _, d := range dirEntries {
		if d.IsDir() || path.Ext(d.Name()) != ".json" {
			continue
		}
		entries = append(entries, entryFor(fsys, d.Name()))
	}
	return entries
}

func entryFor(fsys fs.FS, name string) Entry {
	_, kind, err := readFile(fsys, name)
	if err != nil {
		return Entry{Path: name, Title: name, Err: fmt.Errorf("%s: %w", name, err)}
	}
	var title string
	if kind == KindGroup {
		var g Group
		g, err = LoadGroup(fsys, name)
		title = g.Title
	} else {
		var s Set
		s, err = LoadSet(fsys, name)
		title = s.Title
	}
	if err != nil {
		return Entry{Path: name, Title: name, Kind: kind, Err: err}
	}
	return Entry{Path: name, Title: title, Kind: kind}
}

// LoadCards loads the sets at names and returns their cards in order.
func LoadCards(fsys fs.FS, names []string) ([]Card, error) {
	var cards []Card
	for _, name := range names {
		set, err := LoadSet(fsys, name)
		if err != nil {
			return nil, err
		}
		cards = append(cards, set.Cards...)
	}
	return cards, nil
}
