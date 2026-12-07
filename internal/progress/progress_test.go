package progress_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/progress"
)

func card(set, front string) deck.Card { return deck.Card{Front: front, Back: "b", Set: set} }

func TestOpenMissingFileGivesEmptyStore(t *testing.T) {
	s, err := progress.Open(filepath.Join(t.TempDir(), "nested", "progress.json"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if seen, _ := s.Status("a.json", "x"); seen {
		t.Error("empty store reports a card as seen")
	}
}

func TestRecordedAnswersSurviveSaveAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	s, err := progress.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Record("a.json", "one", true)
	s.Record("a.json", "two", false)
	s.Record("b.json", "one", false)
	if err = s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	again, err := progress.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	checks := []struct {
		set, front  string
		seen, right bool
	}{
		{"a.json", "one", true, true},
		{"a.json", "two", true, false},
		{"b.json", "one", true, false},
		{"b.json", "two", false, false},
	}
	for _, c := range checks {
		seen, right := again.Status(c.set, c.front)
		if seen != c.seen || right != c.right {
			t.Errorf("%s %s = seen %v right %v, want %v %v", c.set, c.front, seen, right, c.seen, c.right)
		}
	}
}

func TestLaterAnswerReplacesEarlier(t *testing.T) {
	s, _ := progress.Open("")
	s.Record("a.json", "one", false)
	s.Record("a.json", "one", true)
	if _, right := s.Status("a.json", "one"); !right {
		t.Error("a right answer after a wrong one should count as right")
	}
}

func TestClearRemovesOnlyGivenSets(t *testing.T) {
	s, _ := progress.Open("")
	s.Record("a.json", "one", true)
	s.Record("b.json", "one", true)
	s.Record("c.json", "one", true)

	s.Clear("a.json", "c.json")

	if seen, _ := s.Status("a.json", "one"); seen {
		t.Error("a.json should be cleared")
	}
	if seen, _ := s.Status("b.json", "one"); !seen {
		t.Error("b.json should be kept")
	}
	if seen, _ := s.Status("c.json", "one"); seen {
		t.Error("c.json should be cleared")
	}
}

func TestCounts(t *testing.T) {
	s, _ := progress.Open("")
	s.Record("a.json", "one", true)
	s.Record("a.json", "two", false)
	s.Record("b.json", "one", false)
	s.Record("gone.json", "x", false)

	cards := []deck.Card{card("a.json", "one"), card("a.json", "two"), card("a.json", "three"), card("b.json", "one")}
	seen, missed := s.Counts(cards)

	if seen != 3 || missed != 2 {
		t.Errorf("counts = %d seen %d missed, want 3 and 2", seen, missed)
	}
}

func TestCorruptFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := progress.Open(path); err == nil {
		t.Error("expected an error for a corrupt file")
	}
}

func TestSaveDoesNotLeaveTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	s, _ := progress.Open(filepath.Join(dir, "progress.json"))
	s.Record("a.json", "one", true)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "progress.json" {
		t.Errorf("folder holds %v, want only progress.json", entries)
	}
}

func TestInMemoryStoreNeverWrites(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	s, err := progress.Open("")
	if err != nil {
		t.Fatal(err)
	}
	s.Record("a.json", "one", true)
	if err = s.Save(); err != nil {
		t.Errorf("Save: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("in-memory store wrote %v", entries)
	}
}

func TestSaveCreatesAPrivateFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "goFlash")
	s, _ := progress.Open(filepath.Join(dir, "progress.json"))
	s.Record("a.json", "one", true)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("folder permissions = %o, want no access for group or others", perm)
	}
	file, err := os.Stat(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	if perm := file.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("file permissions = %o, want no access for group or others", perm)
	}
}

func TestProgressFileLinkingOutsideItsFolderIsRefused(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.json")
	if err := os.WriteFile(outside, []byte(`{"sets": {}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "progress.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := progress.Open(link); err == nil {
		t.Error("Open followed a link out of the progress folder")
	}
}

func TestSaveReportsUnwritableFolder(t *testing.T) {
	sub := filepath.Join(t.TempDir(), "sub")
	s, err := progress.Open(filepath.Join(sub, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(sub, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.Record("a.json", "one", true)
	if err = s.Save(); err == nil {
		t.Error("expected an error saving under a file")
	}
}
