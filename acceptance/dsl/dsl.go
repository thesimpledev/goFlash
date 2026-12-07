// Package dsl states flash card scenarios in the language of a learner and
// their card library, and carries them out through a Driver.
package dsl

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Item is one row of a list as the learner sees it.
type Item struct {
	Label   string
	Checked bool
	Invalid bool
	Detail  string
}

// Driver operates the game through one protocol.
type Driver interface {
	Start(cardsDir, progressFile string)
	Press(key string)
	Type(text string)
	WaitSeconds(seconds int)
	Screen() string
	Title() string
	Items() []Item
	Cursor() int
	Card() string
	Score() (right, wrong int)
	Total() int
	Status() string
	Paused() bool
	Quit() bool
}

// Library is a cards folder being prepared for a scenario.
type Library struct {
	t            *testing.T
	dir          string
	progressFile string
}

// NewLibrary returns an empty cards folder with no saved progress.
func NewLibrary(t *testing.T) *Library {
	t.Helper()
	return &Library{t: t, dir: t.TempDir(), progressFile: filepath.Join(t.TempDir(), "progress.json")}
}

// Dir is the folder's path.
func (l *Library) Dir() string { return l.dir }

// ProgressFile is where the learner's progress is kept.
func (l *Library) ProgressFile() string { return l.progressFile }

// HasSet adds a set file whose cards are front, back pairs.
func (l *Library) HasSet(file, title string, frontBack ...string) *Library {
	l.t.Helper()
	cards := make([]map[string]string, 0, len(frontBack)/2)
	for i := 0; i+1 < len(frontBack); i += 2 {
		cards = append(cards, map[string]string{"front": frontBack[i], "back": frontBack[i+1]})
	}
	l.write(file, map[string]any{"title": title, "cards": cards})
	return l
}

// HasGroup adds a group file linking the given set files.
func (l *Library) HasGroup(file, title string, links ...string) *Library {
	l.t.Helper()
	l.write(file, map[string]any{"title": title, "sets": links})
	return l
}

// HasRawFile adds a file with exactly the given contents.
func (l *Library) HasRawFile(file, contents string) *Library {
	l.t.Helper()
	l.writeBytes(file, []byte(contents))
	return l
}

// Moves renames a card file inside the library.
func (l *Library) Moves(from, to string) *Library {
	l.t.Helper()
	if err := os.Rename(filepath.Join(l.dir, from), filepath.Join(l.dir, to)); err != nil {
		l.t.Fatal(err)
	}
	return l
}

func (l *Library) write(file string, v any) {
	l.t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		l.t.Fatal(err)
	}
	l.writeBytes(file, data)
}

func (l *Library) writeBytes(file string, data []byte) {
	l.t.Helper()
	path := filepath.Join(l.dir, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		l.t.Fatal(err)
	}
}

// Learner is someone playing the game.
type Learner struct {
	t *testing.T
	d Driver
}

// NewLearner returns a learner who plays through d.
func NewLearner(t *testing.T, d Driver) *Learner { return &Learner{t: t, d: d} }

// OpensGameWith starts the game on the library.
func (l *Learner) OpensGameWith(lib *Library) *Learner {
	l.d.Start(lib.Dir(), lib.ProgressFile())
	return l
}

// ComesBackLater closes the game and opens it again on the same library.
func (l *Learner) ComesBackLater(lib *Library) *Learner {
	return l.OpensGameWith(lib)
}

// ContinuesWith chooses the progress row whose label starts with prefix.
func (l *Learner) ContinuesWith(prefix string) *Learner {
	l.t.Helper()
	l.assertScreen("progress")
	for range len(l.d.Items()) {
		if strings.HasPrefix(l.d.Items()[l.d.Cursor()].Label, prefix) {
			l.d.Press("enter")
			return l
		}
		l.d.Press("down")
	}
	l.t.Fatalf("no progress choice %q in %+v", prefix, l.d.Items())
	return l
}

// ContinuesWithMissed studies only the cards last answered wrong.
func (l *Learner) ContinuesWithMissed() *Learner { return l.ContinuesWith("Continue with missed") }

// ContinuesWithUnseen studies only the cards never answered.
func (l *Learner) ContinuesWithUnseen() *Learner { return l.ContinuesWith("Continue with unseen") }

// ClearsProgress studies every card after forgetting the old answers.
func (l *Learner) ClearsProgress() *Learner { return l.ContinuesWith("Clear progress") }

// SeesBadge asserts the detail shown beside the labelled choice.
func (l *Learner) SeesBadge(label, detail string) *Learner {
	l.t.Helper()
	for _, it := range l.d.Items() {
		if it.Label == label {
			if it.Detail != detail {
				l.t.Errorf("%q badge = %q, want %q", label, it.Detail, detail)
			}
			return l
		}
	}
	l.t.Errorf("no choice %q", label)
	return l
}

// SeesChoices asserts the labels on the current list screen.
func (l *Learner) SeesChoices(labels ...string) *Learner {
	l.t.Helper()
	got := make([]string, 0, len(l.d.Items()))
	for _, it := range l.d.Items() {
		got = append(got, it.Label)
	}
	if !slices.Equal(got, labels) {
		l.t.Errorf("choices = %q, want %q", got, labels)
	}
	return l
}

// SeesInvalid asserts that the labelled choice is marked invalid.
func (l *Learner) SeesInvalid(label string) *Learner {
	l.t.Helper()
	for _, it := range l.d.Items() {
		if it.Label == label {
			if !it.Invalid {
				l.t.Errorf("%q should be invalid", label)
			}
			return l
		}
	}
	l.t.Errorf("no choice %q", label)
	return l
}

// HighlightsChoice moves the list cursor to the labelled choice.
func (l *Learner) HighlightsChoice(label string) *Learner {
	l.t.Helper()
	for range len(l.d.Items()) {
		if l.d.Items()[l.d.Cursor()].Label == label {
			return l
		}
		l.d.Press("down")
	}
	l.t.Fatalf("no choice %q on screen %s", label, l.d.Screen())
	return l
}

// Picks highlights the labelled choice and selects it.
func (l *Learner) Picks(label string) *Learner {
	l.t.Helper()
	l.HighlightsChoice(label)
	l.d.Press("enter")
	return l
}

// Ticks toggles each labelled set on the group screen.
func (l *Learner) Ticks(labels ...string) *Learner {
	l.t.Helper()
	for _, label := range labels {
		l.HighlightsChoice(label)
		l.d.Press("space")
	}
	return l
}

// ChoosesBack moves to the < Back row with the arrow keys and presses Enter.
func (l *Learner) ChoosesBack() *Learner {
	l.t.Helper()
	return l.Picks("< Back")
}

// ChoosesQuit moves to the Quit row with the arrow keys and presses Enter.
func (l *Learner) ChoosesQuit() *Learner {
	l.t.Helper()
	return l.Picks("Quit")
}

// SearchesFor types text into the list search.
func (l *Learner) SearchesFor(text string) *Learner {
	l.d.Type(text)
	return l
}

// ErasesLetters presses backspace n times.
func (l *Learner) ErasesLetters(n int) *Learner {
	for range n {
		l.d.Press("backspace")
	}
	return l
}

// StartsTicked starts studying the ticked sets.
func (l *Learner) StartsTicked() *Learner {
	l.d.Press("enter")
	return l
}

// Mode settings a learner can choose.
const (
	InOrder      = 0
	ShuffleRetry = 1
	ShuffleOnce  = 2
)

// StudiesWith chooses the order, reverse and timer and starts studying.
// seconds is 0 for no timer, otherwise one of 5, 10, 20, 30.
func (l *Learner) StudiesWith(order int, reverse bool, seconds int) *Learner {
	l.t.Helper()
	l.assertScreen("mode")
	for range order {
		l.d.Press("right")
	}
	l.d.Press("down")
	if reverse {
		l.d.Press("right")
	}
	l.d.Press("down")
	steps := map[int]int{0: 0, 5: 1, 10: 2, 20: 3, 30: 4}[seconds]
	for range steps {
		l.d.Press("right")
	}
	l.d.Press("enter")
	l.assertScreen("study")
	return l
}

// StudiesInOrder starts studying in file order with no options.
func (l *Learner) StudiesInOrder() *Learner { return l.StudiesWith(InOrder, false, 0) }

// SeesCard asserts the text facing up.
func (l *Learner) SeesCard(text string) *Learner {
	l.t.Helper()
	if got := l.d.Card(); got != text {
		l.t.Errorf("card = %q, want %q", got, text)
	}
	return l
}

// FlipsWith turns the card over with the named key.
func (l *Learner) FlipsWith(key string) *Learner {
	l.d.Press(key)
	return l
}

// Flips turns the card over with space.
func (l *Learner) Flips() *Learner { return l.FlipsWith("space") }

// KnewIt flips the card and marks it right.
func (l *Learner) KnewIt() *Learner {
	l.d.Press("space")
	l.d.Press("up")
	return l
}

// MissedIt flips the card and marks it wrong.
func (l *Learner) MissedIt() *Learner {
	l.d.Press("space")
	l.d.Press("down")
	return l
}

// MarksRight presses up.
func (l *Learner) MarksRight() *Learner {
	l.d.Press("up")
	return l
}

// MarksWrong presses down.
func (l *Learner) MarksWrong() *Learner {
	l.d.Press("down")
	return l
}

// MarksRightWithoutFlipping presses up on an unflipped card.
func (l *Learner) MarksRightWithoutFlipping() *Learner {
	l.d.Press("up")
	return l
}

// WaitsSeconds lets time pass.
func (l *Learner) WaitsSeconds(n int) *Learner {
	l.d.WaitSeconds(n)
	return l
}

// AnswersAll answers every remaining card, marking it right when known
// returns true for the text facing up.
func (l *Learner) AnswersAll(known func(card string) bool) []string {
	var seen []string
	for l.d.Screen() == "study" {
		card := l.d.Card()
		seen = append(seen, card)
		if known(card) {
			l.KnewIt()
		} else {
			l.MissedIt()
		}
	}
	return seen
}

// FinishesEarly leaves the study screen for the score.
func (l *Learner) FinishesEarly() *Learner {
	l.d.Press("escape")
	return l
}

// SeesPaused asserts the score screen is for a session with cards left.
func (l *Learner) SeesPaused() *Learner {
	l.t.Helper()
	l.assertScreen("score")
	if !l.d.Paused() {
		l.t.Error("session should be paused")
	}
	return l
}

// Continues picks a paused session back up.
func (l *Learner) Continues() *Learner {
	l.t.Helper()
	l.Picks("Continue")
	l.assertScreen("study")
	return l
}

// GoesBack presses escape.
func (l *Learner) GoesBack() *Learner {
	l.d.Press("escape")
	return l
}

// StudiesMissedCards starts a rerun of the missed cards from the score.
func (l *Learner) StudiesMissedCards() *Learner {
	l.t.Helper()
	l.assertScreen("score")
	l.d.Press("enter")
	return l
}

// SeesScore asserts the score screen's counts.
func (l *Learner) SeesScore(right, wrong int) *Learner {
	l.t.Helper()
	l.assertScreen("score")
	if r, w := l.d.Score(); r != right || w != wrong {
		l.t.Errorf("score = %d right %d wrong, want %d right %d wrong", r, w, right, wrong)
	}
	return l
}

// IsStudyingCards asserts the number of cards in the session.
func (l *Learner) IsStudyingCards(n int) *Learner {
	l.t.Helper()
	l.assertScreen("study")
	if got := l.d.Total(); got != n {
		l.t.Errorf("studying %d cards, want %d", got, n)
	}
	return l
}

// IsOn asserts the screen and its title.
func (l *Learner) IsOn(screen, title string) *Learner {
	l.t.Helper()
	l.assertScreen(screen)
	if got := l.d.Title(); got != title {
		l.t.Errorf("title = %q, want %q", got, title)
	}
	return l
}

// SeesProblemMentioning asserts that a status message contains text.
func (l *Learner) SeesProblemMentioning(text string) *Learner {
	l.t.Helper()
	if !strings.Contains(l.d.Status(), text) {
		l.t.Errorf("status = %q, want it to mention %q", l.d.Status(), text)
	}
	return l
}

// HasLeftTheGame asserts the game asked to quit.
func (l *Learner) HasLeftTheGame() {
	l.t.Helper()
	if !l.d.Quit() {
		l.t.Error("game did not quit")
	}
}

func (l *Learner) assertScreen(want string) {
	l.t.Helper()
	if got := l.d.Screen(); got != want {
		l.t.Fatalf("screen = %s, want %s", got, want)
	}
}
