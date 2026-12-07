package acceptance_test

import (
	"slices"
	"testing"

	"github.com/thesimpledev/goFlash/acceptance/dsl"
)

func TestSetWithNoHistoryGoesStraightToStudyOptions(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Capitals").
			IsOn("mode", "Capitals")
	})
}

func TestMissedCardsAreRememberedBetweenRuns(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := mathLibrary(t)
		learner.OpensGameWith(lib).Picks("Math").Picks("Addition").StudiesInOrder().
			MissedIt().
			KnewIt().
			SeesScore(1, 1).
			ComesBackLater(lib).
			Picks("Math").
			Picks("Addition").
			IsOn("progress", "Addition").
			SeesChoices("Continue with missed (1)", "Missed + unseen (1)", "Do all, keep progress (2)", "Clear progress and do all (2)", "< Back").
			ContinuesWithMissed().
			StudiesInOrder().
			IsStudyingCards(1).
			SeesCard("1 + 1")
	})
}

func TestUnseenCardsAfterFinishingEarly(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := mathLibrary(t)
		learner.OpensGameWith(lib).Picks("Math").Picks("All").StudiesInOrder().
			KnewIt().
			FinishesEarly().
			ComesBackLater(lib).
			Picks("Math").
			Picks("All").
			ContinuesWithUnseen().
			StudiesInOrder().
			IsStudyingCards(3)

		seen := learner.AnswersAll(func(string) bool { return true })
		if want := []string{"2 + 2", "3 - 1", "5 - 2"}; !slices.Equal(seen, want) {
			t.Errorf("unseen cards = %q, want %q", seen, want)
		}
	})
}

func TestAnsweringRightLaterClearsAMiss(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := mathLibrary(t)
		learner.OpensGameWith(lib).Picks("Capitals").StudiesInOrder().
			MissedIt().
			ComesBackLater(lib).
			Picks("Capitals").
			ContinuesWithMissed().
			StudiesInOrder().
			KnewIt().
			ComesBackLater(lib).
			Picks("Capitals").
			SeesChoices("Do all, keep progress (1)", "Clear progress and do all (1)", "< Back")
	})
}

func TestClearingProgressStudiesEverythingAfresh(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := mathLibrary(t)
		learner.OpensGameWith(lib).Picks("Math").Picks("Addition").StudiesInOrder().
			MissedIt().
			MissedIt().
			ComesBackLater(lib).
			Picks("Math").
			Picks("Addition").
			ClearsProgress().
			StudiesInOrder().
			IsStudyingCards(2).
			FinishesEarly().
			ComesBackLater(lib).
			Picks("Math").
			SeesBadge("Addition", "2 cards").
			Picks("Addition").
			IsOn("mode", "Addition")
	})
}

func TestBadgesShowProgress(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := mathLibrary(t)
		learner.OpensGameWith(lib).
			SeesBadge("Math", "4 cards").
			SeesBadge("Capitals", "1 card").
			Picks("Math").Picks("Subtraction").StudiesInOrder().
			MissedIt().
			KnewIt().
			Picks("Back to sets").
			SeesBadge("Math", "2/4 seen, 1 missed").
			Picks("Math").
			SeesBadge("Subtraction", "2/2 seen, 1 missed").
			SeesBadge("Addition", "2 cards")
	})
}
