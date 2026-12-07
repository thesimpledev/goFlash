package deck_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/thesimpledev/goFlash/internal/deck"
)

const additionJSON = `{"title": "Addition", "cards": [{"front": "1 + 1", "back": "2"}, {"front": "2 + 2", "back": "4"}]}`

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func TestLoadSetReadsTitleAndCards(t *testing.T) {
	fsys := fstest.MapFS{"addition.json": file(additionJSON)}

	set, err := deck.LoadSet(fsys, "addition.json")
	if err != nil {
		t.Fatalf("LoadSet: %v", err)
	}
	if set.Title != "Addition" {
		t.Errorf("title = %q, want Addition", set.Title)
	}
	want := []deck.Card{{Front: "1 + 1", Back: "2", Set: "addition.json"}, {Front: "2 + 2", Back: "4", Set: "addition.json"}}
	if len(set.Cards) != len(want) {
		t.Fatalf("got %d cards, want %d", len(set.Cards), len(want))
	}
	for i := range want {
		if set.Cards[i] != want[i] {
			t.Errorf("card %d = %+v, want %+v", i, set.Cards[i], want[i])
		}
	}
}

func TestLoadSetRejectsInvalidFiles(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
	}{
		{"both cards and sets", `{"title": "X", "cards": [{"front": "a", "back": "b"}], "sets": ["y.json"]}`, deck.ErrBothKinds},
		{"neither cards nor sets", `{"title": "X"}`, deck.ErrNoKind},
		{"empty cards", `{"title": "X", "cards": []}`, deck.ErrEmptySet},
		{"missing title", `{"cards": [{"front": "a", "back": "b"}]}`, deck.ErrMissingTitle},
		{"empty front", `{"title": "X", "cards": [{"front": "", "back": "b"}]}`, deck.ErrEmptyCard},
		{"empty back", `{"title": "X", "cards": [{"front": "a", "back": " "}]}`, deck.ErrEmptyCard},
		{"is a group", `{"title": "X", "sets": ["y.json"]}`, deck.ErrNotSet},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{"x.json": file(tt.data)}
			_, err := deck.LoadSet(fsys, "x.json")
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLoadSetRejectsMalformedJSON(t *testing.T) {
	tests := map[string]string{
		"syntax":         `{"title": "X", "cards": [`,
		"unknown member": `{"title": "X", "cards": [{"front": "a", "back": "b"}], "extra": 1}`,
		"duplicate name": `{"title": "X", "title": "Y", "cards": [{"front": "a", "back": "b"}]}`,
		"set in a card":  `{"title": "X", "cards": [{"front": "a", "back": "b", "Set": "y"}]}`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{"x.json": file(data)}
			if _, err := deck.LoadSet(fsys, "x.json"); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestLoadSetReportsMissingFile(t *testing.T) {
	if _, err := deck.LoadSet(fstest.MapFS{}, "nope.json"); err == nil {
		t.Error("expected an error")
	}
}

func TestLoadGroupResolvesLinksRelativeToGroupFile(t *testing.T) {
	fsys := fstest.MapFS{
		"math.json":          file(`{"title": "Math", "sets": ["math/addition.json", "math/sub.json"]}`),
		"math/addition.json": file(additionJSON),
		"math/sub.json":      file(`{"title": "Subtraction", "cards": [{"front": "2 - 1", "back": "1"}]}`),
	}

	group, err := deck.LoadGroup(fsys, "math.json")
	if err != nil {
		t.Fatalf("LoadGroup: %v", err)
	}
	if group.Title != "Math" {
		t.Errorf("title = %q, want Math", group.Title)
	}
	want := []deck.Member{{Path: "math/addition.json", Title: "Addition"}, {Path: "math/sub.json", Title: "Subtraction"}}
	if len(group.Members) != len(want) {
		t.Fatalf("got %d members, want %d", len(group.Members), len(want))
	}
	for i := range want {
		if group.Members[i] != want[i] {
			t.Errorf("member %d = %+v, want %+v", i, group.Members[i], want[i])
		}
	}
}

func TestLoadGroupInSubfolderResolvesFromThatFolder(t *testing.T) {
	fsys := fstest.MapFS{
		"a/group.json":  file(`{"title": "G", "sets": ["b/set.json"]}`),
		"a/b/set.json":  file(additionJSON),
		"b/set.json":    file(`{"title": "Wrong", "cards": [{"front": "a", "back": "b"}]}`),
		"a/b/other.txt": file("x"),
	}
	group, err := deck.LoadGroup(fsys, "a/group.json")
	if err != nil {
		t.Fatalf("LoadGroup: %v", err)
	}
	if group.Members[0].Path != "a/b/set.json" || group.Members[0].Title != "Addition" {
		t.Errorf("member = %+v", group.Members[0])
	}
}

func TestLoadGroupRejectsBadLinks(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		want  error
	}{
		{
			name:  "missing link",
			files: fstest.MapFS{"g.json": file(`{"title": "G", "sets": ["missing.json"]}`)},
			want:  deck.ErrBadLink,
		},
		{
			name:  "link escapes folder",
			files: fstest.MapFS{"g.json": file(`{"title": "G", "sets": ["../outside.json"]}`)},
			want:  deck.ErrBadLink,
		},
		{
			name: "nested group",
			files: fstest.MapFS{
				"g.json": file(`{"title": "G", "sets": ["h.json"]}`),
				"h.json": file(`{"title": "H", "sets": ["s.json"]}`),
				"s.json": file(additionJSON),
			},
			want: deck.ErrNestedGroup,
		},
		{
			name:  "empty sets list",
			files: fstest.MapFS{"g.json": file(`{"title": "G", "sets": []}`)},
			want:  deck.ErrEmptyGroup,
		},
		{
			name: "invalid linked set",
			files: fstest.MapFS{
				"g.json": file(`{"title": "G", "sets": ["s.json"]}`),
				"s.json": file(`{"title": "S", "cards": []}`),
			},
			want: deck.ErrEmptySet,
		},
		{
			name:  "is a set",
			files: fstest.MapFS{"g.json": file(additionJSON)},
			want:  deck.ErrNotGroup,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := deck.LoadGroup(tt.files, "g.json")
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestListShowsOnlyTopLevelJSONSortedByName(t *testing.T) {
	fsys := fstest.MapFS{
		"math.json":             file(`{"title": "Math", "sets": ["math/subtraction.json"]}`),
		"math/subtraction.json": file(`{"title": "Subtraction", "cards": [{"front": "2 - 1", "back": "1"}]}`),
		"addition.json":         file(additionJSON),
		"notes.txt":             file("ignored"),
		"folder.json/inner":     file("a directory named like json is ignored"),
	}

	entries := deck.List(fsys)

	want := []deck.Entry{
		{Path: "addition.json", Title: "Addition", Kind: deck.KindSet},
		{Path: "math.json", Title: "Math", Kind: deck.KindGroup},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries %+v, want %d", len(entries), entries, len(want))
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, entries[i], want[i])
		}
	}
}

func TestListPromotedSetAppearsAtTopLevel(t *testing.T) {
	fsys := fstest.MapFS{
		"math.json":          file(`{"title": "Math", "sets": ["math/addition.json"]}`),
		"math/addition.json": file(additionJSON),
		"subtraction.json":   file(`{"title": "Subtraction", "cards": [{"front": "2 - 1", "back": "1"}]}`),
	}

	entries := deck.List(fsys)

	if len(entries) != 2 || entries[1].Title != "Subtraction" || entries[1].Kind != deck.KindSet {
		t.Errorf("entries = %+v, want Math group then Subtraction set", entries)
	}
}

func TestListReportsInvalidFilesWithError(t *testing.T) {
	fsys := fstest.MapFS{
		"bad.json":   file(`{"title": "Bad"}`),
		"group.json": file(`{"title": "G", "sets": ["missing.json"]}`),
	}

	entries := deck.List(fsys)

	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if !errors.Is(entries[0].Err, deck.ErrNoKind) {
		t.Errorf("bad.json err = %v, want ErrNoKind", entries[0].Err)
	}
	if entries[0].Title != "bad.json" {
		t.Errorf("invalid entry title = %q, want file name", entries[0].Title)
	}
	if !errors.Is(entries[1].Err, deck.ErrBadLink) {
		t.Errorf("group.json err = %v, want ErrBadLink", entries[1].Err)
	}
}

func TestListOfMissingFolderIsEmpty(t *testing.T) {
	if entries := deck.List(fstest.MapFS{}); len(entries) != 0 {
		t.Errorf("entries = %+v, want none", entries)
	}
}

func TestLoadCardsCombinesSetsInOrder(t *testing.T) {
	fsys := fstest.MapFS{
		"a.json": file(`{"title": "A", "cards": [{"front": "a1", "back": "1"}]}`),
		"b.json": file(`{"title": "B", "cards": [{"front": "b1", "back": "1"}, {"front": "b2", "back": "2"}]}`),
	}

	cards, err := deck.LoadCards(fsys, []string{"b.json", "a.json"})
	if err != nil {
		t.Fatalf("LoadCards: %v", err)
	}
	fronts := make([]string, 0, len(cards))
	for _, c := range cards {
		fronts = append(fronts, c.Front)
	}
	if got := strings.Join(fronts, ","); got != "b1,b2,a1" {
		t.Errorf("fronts = %s, want b1,b2,a1", got)
	}
	if cards[0].Set != "b.json" || cards[2].Set != "a.json" {
		t.Errorf("sets = %q, %q, want b.json and a.json", cards[0].Set, cards[2].Set)
	}
}

func TestLoadCardsFailsOnBadSet(t *testing.T) {
	if _, err := deck.LoadCards(fstest.MapFS{}, []string{"missing.json"}); err == nil {
		t.Error("expected an error")
	}
}
