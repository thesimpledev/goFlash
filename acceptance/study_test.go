package acceptance_test

import (
	"slices"
	"testing"

	"github.com/thesimpledev/goFlash/acceptance/drivers/inprocess"
	"github.com/thesimpledev/goFlash/acceptance/dsl"
)

var drivers = map[string]func() dsl.Driver{
	"inprocess": func() dsl.Driver { return &inprocess.Driver{} },
}

// scenario runs fn once against every driver.
func scenario(t *testing.T, fn func(t *testing.T, learner *dsl.Learner)) {
	t.Helper()
	for name, newDriver := range drivers {
		t.Run(name, func(t *testing.T) {
			fn(t, dsl.NewLearner(t, newDriver()))
		})
	}
}

func mathLibrary(t *testing.T) *dsl.Library {
	return dsl.NewLibrary(t).
		HasGroup("math.json", "Math", "math/addition.json", "math/subtraction.json").
		HasSet("math/addition.json", "Addition", "1 + 1", "2", "2 + 2", "4").
		HasSet("math/subtraction.json", "Subtraction", "3 - 1", "2", "5 - 2", "3").
		HasSet("capitals.json", "Capitals", "France", "Paris")
}

func TestPickerShowsOnlyTopLevelFiles(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			SeesChoices("Capitals", "Math", "Quit")
	})
}

func TestSetMovedToTopLevelAppearsInPicker(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := dsl.NewLibrary(t).
			HasGroup("math.json", "Math", "math/addition.json").
			HasSet("math/addition.json", "Addition", "1 + 1", "2").
			HasSet("math/subtraction.json", "Subtraction", "3 - 1", "2").
			Moves("math/subtraction.json", "subtraction.json")

		learner.OpensGameWith(lib).
			SeesChoices("Math", "Subtraction", "Quit").
			Picks("Subtraction").
			IsOn("mode", "Subtraction").
			StudiesInOrder().
			SeesCard("3 - 1")
	})
}

func TestStudyingOneSetFromAGroup(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Math").
			IsOn("group", "Math").
			SeesChoices("All", "Addition", "Subtraction", "< Back").
			Ticks("Subtraction").
			StartsTicked().
			IsOn("mode", "Subtraction").
			StudiesInOrder().
			IsStudyingCards(2).
			SeesCard("3 - 1").
			MissedIt().
			KnewIt().
			SeesScore(1, 1)
	})
}

func TestStudyingAllOfAGroup(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Math").
			Picks("All").
			IsOn("mode", "Math").
			StudiesInOrder().
			IsStudyingCards(4)
	})
}

func TestGroupLinkingAGroupIsShownAsInvalid(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := dsl.NewLibrary(t).
			HasGroup("outer.json", "Outer", "inner.json").
			HasGroup("inner.json", "Inner", "set.json").
			HasSet("set.json", "Set", "a", "b")

		learner.OpensGameWith(lib).
			SeesInvalid("outer.json").
			Picks("outer.json").
			IsOn("picker", "Choose a card set").
			SeesProblemMentioning("group links another group")
	})
}

func TestBrokenFileIsShownAsInvalid(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		lib := dsl.NewLibrary(t).HasRawFile("broken.json", `{"title": "Broken", "cards": [`)

		learner.OpensGameWith(lib).
			SeesInvalid("broken.json").
			Picks("broken.json").
			SeesProblemMentioning("broken.json")
	})
}

func TestEveryFlipKeyTurnsTheCard(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Capitals").StudiesInOrder()
		for _, key := range []string{"space", "left", "right"} {
			learner.SeesCard("France").FlipsWith(key).SeesCard("Paris").FlipsWith(key)
		}
	})
}

func TestMarkingRequiresAFlip(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Capitals").StudiesInOrder().
			MarksRightWithoutFlipping().
			SeesCard("France").
			KnewIt().
			SeesScore(1, 0)
	})
}

func TestInOrderShowsCardsAsWritten(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").StudiesInOrder()

		seen := learner.AnswersAll(func(string) bool { return true })

		if want := []string{"1 + 1", "2 + 2", "3 - 1", "5 - 2"}; !slices.Equal(seen, want) {
			t.Errorf("seen %q, want %q", seen, want)
		}
		learner.SeesScore(4, 0)
	})
}

func TestShuffleSinglePassShowsEachCardOnce(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").
			StudiesWith(dsl.ShuffleOnce, false, 0)

		seen := learner.AnswersAll(func(string) bool { return false })

		slices.Sort(seen)
		if want := []string{"1 + 1", "2 + 2", "3 - 1", "5 - 2"}; !slices.Equal(seen, want) {
			t.Errorf("seen %q, want each card once", seen)
		}
		learner.SeesScore(0, 4)
	})
}

func TestShuffleRetryRepeatsMissedCardsUntilKnown(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").
			StudiesWith(dsl.ShuffleRetry, false, 0)
		missesLeft := 2

		seen := learner.AnswersAll(func(card string) bool {
			if card == "2 + 2" && missesLeft > 0 {
				missesLeft--
				return false
			}
			return true
		})

		if n := len(seen); n != 6 {
			t.Errorf("saw %d cards %q, want 6 (2 + 2 three times)", n, seen)
		}
		learner.SeesScore(3, 1)
	})
}

func TestReverseShowsTheBackFirst(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Capitals").
			StudiesWith(dsl.InOrder, true, 0).
			SeesCard("Paris").
			Flips().
			SeesCard("France")
	})
}

func TestTimedCardThatRunsOutCountsAsWrong(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("Addition").
			StudiesWith(dsl.InOrder, false, 5).
			WaitsSeconds(4).
			SeesCard("1 + 1").
			WaitsSeconds(1).
			SeesCard("2 + 2").
			KnewIt().
			SeesScore(1, 1)
	})
}

func TestMissedOnlyRerunHasExactlyTheMissedCards(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").StudiesInOrder()
		learner.AnswersAll(func(card string) bool { return card != "2 + 2" && card != "5 - 2" })

		learner.SeesScore(2, 2).
			StudiesMissedCards().
			IsStudyingCards(2)
		seen := learner.AnswersAll(func(string) bool { return true })

		if want := []string{"2 + 2", "5 - 2"}; !slices.Equal(seen, want) {
			t.Errorf("rerun saw %q, want %q", seen, want)
		}
		learner.SeesScore(2, 0)
	})
}

func TestFinishingEarlyShowsTheScoreSoFar(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").StudiesInOrder().
			MissedIt().
			FinishesEarly().
			SeesScore(0, 1).
			GoesBack().
			IsOn("picker", "Choose a card set")
	})
}

func TestSearchingThePickerNarrowsTheChoices(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			SearchesFor("cap").
			SeesChoices("Capitals").
			ErasesLetters(3).
			SeesChoices("Capitals", "Math", "Quit").
			SearchesFor("MATH").
			Picks("Math").
			IsOn("group", "Math")
	})
}

func TestSearchingAGroupAndTickingAcrossSearches(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Math").
			SearchesFor("add").
			SeesChoices("All matching", "Addition", "< Back").
			Ticks("Addition").
			GoesBack().
			SeesChoices("All", "Addition", "Subtraction", "< Back").
			SearchesFor("sub").
			Ticks("Subtraction").
			StartsTicked().
			IsOn("mode", "Math").
			StudiesInOrder().
			IsStudyingCards(4)
	})
}

func TestEverythingCanBeDoneWithArrowsAndEnter(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Math").
			Picks("Addition").
			IsOn("mode", "Addition").
			ChoosesBack().
			IsOn("group", "Math").
			ChoosesBack().
			IsOn("picker", "Choose a card set").
			Picks("Math").
			Picks("Addition").
			StudiesInOrder().
			FlipsWith("right").MarksWrong().
			FlipsWith("left").MarksRight().
			SeesScore(1, 1).
			Picks("Study missed cards").
			IsStudyingCards(1).
			FlipsWith("right").MarksRight().
			SeesScore(1, 0).
			Picks("Back to sets").
			IsOn("picker", "Choose a card set").
			ChoosesQuit().
			HasLeftTheGame()
	})
}

func TestPausedSessionCanBeContinued(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).Picks("Math").Picks("All").StudiesInOrder().
			MissedIt().
			FinishesEarly().
			SeesPaused().
			SeesChoices("Continue", "Study missed cards", "Back to sets").
			Continues().
			SeesCard("2 + 2")

		seen := learner.AnswersAll(func(string) bool { return true })

		if want := []string{"2 + 2", "3 - 1", "5 - 2"}; !slices.Equal(seen, want) {
			t.Errorf("after continuing saw %q, want %q", seen, want)
		}
		learner.SeesScore(3, 1).
			SeesChoices("Study missed cards", "Back to sets")
	})
}

func TestEscapeWalksBackThroughTheScreens(t *testing.T) {
	scenario(t, func(t *testing.T, learner *dsl.Learner) {
		learner.OpensGameWith(mathLibrary(t)).
			Picks("Math").
			Picks("Addition").
			IsOn("mode", "Addition").
			GoesBack().
			IsOn("group", "Math").
			GoesBack().
			IsOn("picker", "Choose a card set").
			GoesBack().
			HasLeftTheGame()
	})
}
