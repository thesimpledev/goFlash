package session_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/session"
)

func cards(fronts ...string) []deck.Card {
	out := make([]deck.Card, 0, len(fronts))
	for _, f := range fronts {
		out = append(out, deck.Card{Front: f, Back: f + "-back"})
	}
	return out
}

func newRand() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

func mustNew(t *testing.T, c []deck.Card, opts session.Options) *session.Session {
	t.Helper()
	s, err := session.New(c, opts, newRand())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

// answer flips the current card and marks it.
func answer(s *session.Session, right bool) {
	s.Flip()
	if right {
		s.MarkRight()
	} else {
		s.MarkWrong()
	}
}

// fronts answers every remaining card with mark and records the fronts seen.
func fronts(s *session.Session, mark func(front string) bool) []string {
	var seen []string
	for !s.Done() {
		front := s.Card().Front
		seen = append(seen, front)
		answer(s, mark(front))
	}
	return seen
}

func TestNewRejectsNoCards(t *testing.T) {
	if _, err := session.New(nil, session.Options{}, newRand()); !errors.Is(err, session.ErrNoCards) {
		t.Errorf("err = %v, want ErrNoCards", err)
	}
}

func TestNewRejectsShuffleWithoutRand(t *testing.T) {
	for _, order := range []session.Order{session.ShuffleRetry, session.ShuffleOnce} {
		if _, err := session.New(cards("a"), session.Options{Order: order}, nil); !errors.Is(err, session.ErrNoRand) {
			t.Errorf("order %v: err = %v, want ErrNoRand", order, err)
		}
	}
}

func TestInOrderShowsCardsInFileOrderOnce(t *testing.T) {
	s := mustNew(t, cards("a", "b", "c"), session.Options{Order: session.InOrder})

	got := fronts(s, func(f string) bool { return f != "b" })

	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("order = %v, want a b c", got)
	}
	if right, wrong := s.Score(); right != 2 || wrong != 1 {
		t.Errorf("score = %d/%d, want 2 right 1 wrong", right, wrong)
	}
}

func TestShuffleOnceShowsEveryCardOnceInShuffledOrder(t *testing.T) {
	in := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	s := mustNew(t, cards(in...), session.Options{Order: session.ShuffleOnce})

	got := fronts(s, func(string) bool { return false })

	if slices.Equal(got, in) {
		t.Errorf("order %v was not shuffled", got)
	}
	sorted := slices.Clone(got)
	slices.Sort(sorted)
	if !slices.Equal(sorted, in) {
		t.Errorf("cards seen = %v, want each of %v once", got, in)
	}
	if right, wrong := s.Score(); right != 0 || wrong != len(in) {
		t.Errorf("score = %d/%d, want 0 right %d wrong", right, wrong, len(in))
	}
}

func TestShuffleRetryRepeatsMissesUntilRight(t *testing.T) {
	s := mustNew(t, cards("a", "b", "c"), session.Options{Order: session.ShuffleRetry})
	misses := map[string]int{"b": 2}

	got := fronts(s, func(f string) bool {
		if misses[f] > 0 {
			misses[f]--
			return false
		}
		return true
	})

	count := map[string]int{}
	for _, f := range got {
		count[f]++
	}
	if count["a"] != 1 || count["b"] != 3 || count["c"] != 1 {
		t.Errorf("times seen = %v, want a:1 b:3 c:1", count)
	}
	if right, wrong := s.Score(); right != 2 || wrong != 1 {
		t.Errorf("score = %d/%d, want first attempts 2 right 1 wrong", right, wrong)
	}
}

func TestMarkBeforeFlipIsIgnored(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{})

	s.MarkRight()
	s.MarkWrong()

	if s.Card().Front != "a" {
		t.Errorf("card = %q, want still a", s.Card().Front)
	}
	if right, wrong := s.Score(); right != 0 || wrong != 0 {
		t.Errorf("score = %d/%d, want 0/0", right, wrong)
	}
}

func TestFlipShowsOtherSide(t *testing.T) {
	s := mustNew(t, cards("a"), session.Options{})
	if s.Flipped() || s.Shown() != "a" {
		t.Fatalf("before flip shown %q flipped %v", s.Shown(), s.Flipped())
	}
	s.Flip()
	if !s.Flipped() || s.Shown() != "a-back" {
		t.Errorf("after flip shown %q flipped %v", s.Shown(), s.Flipped())
	}
	s.Flip()
	if s.Flipped() || s.Shown() != "a" {
		t.Errorf("after second flip shown %q flipped %v", s.Shown(), s.Flipped())
	}
}

func TestReverseShowsBackFirst(t *testing.T) {
	s := mustNew(t, cards("a"), session.Options{Reverse: true})
	if s.Shown() != "a-back" {
		t.Errorf("shown = %q, want a-back", s.Shown())
	}
	s.Flip()
	if s.Shown() != "a" {
		t.Errorf("shown after flip = %q, want a", s.Shown())
	}
}

func TestTimerExpiryMarksWrongAndAdvances(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{TimerTicks: 3})

	if s.TicksLeft() != 3 {
		t.Fatalf("ticks left = %d, want 3", s.TicksLeft())
	}
	s.Tick()
	s.Tick()
	if s.Card().Front != "a" {
		t.Fatalf("advanced early to %q", s.Card().Front)
	}
	s.Tick()

	if s.Card().Front != "b" {
		t.Errorf("card = %q, want b after expiry", s.Card().Front)
	}
	if right, wrong := s.Score(); right != 0 || wrong != 1 {
		t.Errorf("score = %d/%d, want 0 right 1 wrong", right, wrong)
	}
	if s.TicksLeft() != 3 {
		t.Errorf("timer = %d, want reset to 3 for next card", s.TicksLeft())
	}
}

func TestTimerResetsAfterAnswer(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{TimerTicks: 5})
	s.Tick()
	s.Tick()
	answer(s, true)
	if s.TicksLeft() != 5 {
		t.Errorf("ticks left = %d, want 5", s.TicksLeft())
	}
}

func TestTickWithoutTimerDoesNothing(t *testing.T) {
	s := mustNew(t, cards("a"), session.Options{})
	for range 1000 {
		s.Tick()
	}
	if s.Done() || s.TicksLeft() != 0 {
		t.Errorf("done %v ticks %d, want not done and no timer", s.Done(), s.TicksLeft())
	}
}

func TestMissedListsEachWrongCardOnceInOrderOfFirstMiss(t *testing.T) {
	s := mustNew(t, cards("a", "b", "c", "d"), session.Options{Order: session.InOrder})
	fronts(s, func(f string) bool { return f == "a" || f == "c" })

	missed := s.Missed()

	if len(missed) != 2 || missed[0].Front != "b" || missed[1].Front != "d" {
		t.Errorf("missed = %+v, want b then d", missed)
	}
}

func TestMissedInRetryCountsCardOnce(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{Order: session.ShuffleRetry})
	misses := map[string]int{"a": 3}
	fronts(s, func(f string) bool {
		if misses[f] > 0 {
			misses[f]--
			return false
		}
		return true
	})

	if missed := s.Missed(); len(missed) != 1 || missed[0].Front != "a" {
		t.Errorf("missed = %+v, want only a", missed)
	}
}

func TestProgress(t *testing.T) {
	s := mustNew(t, cards("a", "b", "c"), session.Options{})
	if s.Answered() != 0 || s.Total() != 3 || s.Remaining() != 3 {
		t.Fatalf("answered %d total %d remaining %d", s.Answered(), s.Total(), s.Remaining())
	}
	answer(s, true)
	if s.Answered() != 1 || s.Remaining() != 2 {
		t.Errorf("answered %d remaining %d, want 1 and 2", s.Answered(), s.Remaining())
	}
}

func TestDoneSessionIgnoresInput(t *testing.T) {
	s := mustNew(t, cards("a"), session.Options{TimerTicks: 1})
	answer(s, true)
	if !s.Done() {
		t.Fatal("expected done")
	}
	s.Flip()
	s.MarkWrong()
	s.Tick()
	if right, wrong := s.Score(); right != 1 || wrong != 0 {
		t.Errorf("score = %d/%d, want 1/0", right, wrong)
	}
	if s.Card() != (deck.Card{}) {
		t.Errorf("card = %+v, want zero card when done", s.Card())
	}
}

type given struct {
	front string
	right bool
}

func recorder(got *[]given) func(deck.Card, bool) {
	return func(c deck.Card, right bool) { *got = append(*got, given{c.Front, right}) }
}

func TestOnAnswerReportsEveryMark(t *testing.T) {
	var got []given
	s := mustNew(t, cards("a", "b"), session.Options{OnAnswer: recorder(&got)})

	answer(s, true)
	answer(s, false)

	if len(got) != 2 || got[0] != (given{"a", true}) || got[1] != (given{"b", false}) {
		t.Errorf("answers = %+v, want a right then b wrong", got)
	}
}

func TestOnAnswerReportsTimerExpiryAsWrong(t *testing.T) {
	var got []given
	s := mustNew(t, cards("a"), session.Options{TimerTicks: 2, OnAnswer: recorder(&got)})
	s.Tick()
	s.Tick()
	if len(got) != 1 || got[0] != (given{"a", false}) {
		t.Errorf("answers = %+v, want a wrong", got)
	}
}

func TestOnAnswerReportsEveryRetry(t *testing.T) {
	var got []given
	s := mustNew(t, cards("a"), session.Options{Order: session.ShuffleRetry, OnAnswer: recorder(&got)})
	answer(s, false)
	answer(s, false)
	answer(s, true)
	if len(got) != 3 || got[2] != (given{"a", true}) {
		t.Errorf("answers = %+v, want three answers ending right", got)
	}
}

func TestOnAnswerIsNotCalledForIgnoredMarks(t *testing.T) {
	var got []given
	s := mustNew(t, cards("a"), session.Options{OnAnswer: recorder(&got)})
	s.MarkRight()
	if len(got) != 0 {
		t.Errorf("answers = %+v, want none before a flip", got)
	}
}

func TestResumeTurnsTheCardBackOver(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{})
	s.Flip()
	s.Resume()
	if s.Flipped() || s.Card().Front != "a" {
		t.Errorf("flipped %v card %q, want unflipped a", s.Flipped(), s.Card().Front)
	}
}

func TestResumeRestartsTheTimer(t *testing.T) {
	s := mustNew(t, cards("a", "b"), session.Options{TimerTicks: 10})
	for range 7 {
		s.Tick()
	}
	s.Resume()
	if s.TicksLeft() != 10 {
		t.Errorf("ticks left = %d, want 10", s.TicksLeft())
	}
}

func TestResumeOnDoneSessionChangesNothing(t *testing.T) {
	s := mustNew(t, cards("a"), session.Options{})
	answer(s, true)
	s.Resume()
	if !s.Done() || s.Flipped() {
		t.Errorf("done %v flipped %v, want done and unflipped", s.Done(), s.Flipped())
	}
	if right, wrong := s.Score(); right != 1 || wrong != 0 {
		t.Errorf("score = %d/%d, want 1/0", right, wrong)
	}
}

func TestNewDoesNotChangeCallerCards(t *testing.T) {
	in := cards("a", "b", "c", "d", "e")
	before := slices.Clone(in)
	mustNew(t, in, session.Options{Order: session.ShuffleOnce})
	if !slices.Equal(in, before) {
		t.Error("New reordered the caller's slice")
	}
}
