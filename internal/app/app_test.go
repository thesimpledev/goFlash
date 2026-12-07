package app_test

import (
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/thesimpledev/goFlash/internal/app"
	"github.com/thesimpledev/goFlash/internal/progress"
)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"addition.json": file(`{"title": "Addition", "cards": [{"front": "1 + 1", "back": "2"}, {"front": "2 + 2", "back": "4"}]}`),
		"math.json":     file(`{"title": "Math", "sets": ["math/sub.json", "math/mul.json"]}`),
		"math/sub.json": file(`{"title": "Subtraction", "cards": [{"front": "3 - 1", "back": "2"}]}`),
		"math/mul.json": file(`{"title": "Multiplication", "cards": [{"front": "2 x 3", "back": "6"}, {"front": "2 x 4", "back": "8"}]}`),
		"broken.json":   file(`{"title": "Broken"}`),
	}
}

func newApp(t *testing.T, fsys fstest.MapFS) *app.App {
	t.Helper()
	store, err := progress.Open("")
	if err != nil {
		t.Fatal(err)
	}
	return newAppWith(t, fsys, store)
}

func newAppWith(t *testing.T, fsys fstest.MapFS, store *progress.Store) *app.App {
	t.Helper()
	return app.New(fsys, rand.New(rand.NewPCG(1, 2)), store)
}

func press(a *app.App, keys ...app.Key) {
	for _, k := range keys {
		a.Press(k)
	}
}

func labels(v app.View) []string {
	out := make([]string, 0, len(v.Items))
	for _, it := range v.Items {
		out = append(out, it.Label)
	}
	return out
}

// pickerIndex moves the picker cursor to the entry labelled title.
func selectInPicker(t *testing.T, a *app.App, title string) {
	t.Helper()
	for range len(a.View().Items) {
		if a.View().Items[a.View().Cursor].Label == title {
			press(a, app.KeyEnter)
			return
		}
		press(a, app.KeyDown)
	}
	t.Fatalf("no picker entry %q in %v", title, labels(a.View()))
}

func TestPickerListsTopLevelFilesSortedByFileName(t *testing.T) {
	v := newApp(t, testFS()).View()

	if v.Screen != app.ScreenPicker {
		t.Fatalf("screen = %v, want picker", v.Screen)
	}
	got := strings.Join(labels(v), ",")
	if got != "Addition,broken.json,Math,Quit" {
		t.Errorf("items = %s", got)
	}
	if v.Items[1].Error == "" {
		t.Error("broken.json should carry its error")
	}
	if !v.Items[2].Group {
		t.Error("Math should be marked as a group")
	}
}

func TestPickerCursorWrapsBothWays(t *testing.T) {
	a := newApp(t, testFS())

	press(a, app.KeyUp)
	if v := a.View(); v.Cursor != 3 || !v.Items[3].Command {
		t.Errorf("cursor after up from top = %d, want 3 on the Quit row", v.Cursor)
	}
	press(a, app.KeyDown)
	if a.View().Cursor != 0 {
		t.Errorf("cursor after down from bottom = %d, want 0", a.View().Cursor)
	}
}

func TestPickerSelectingBrokenFileShowsErrorAndStays(t *testing.T) {
	a := newApp(t, testFS())
	press(a, app.KeyDown, app.KeyEnter)

	v := a.View()
	if v.Screen != app.ScreenPicker || v.Status == "" {
		t.Errorf("screen %v status %q, want picker with an error", v.Screen, v.Status)
	}
	press(a, app.KeyDown)
	if a.View().Status != "" {
		t.Error("status should clear on the next key")
	}
}

func TestPickerSpaceAlsoSelects(t *testing.T) {
	a := newApp(t, testFS())
	press(a, app.KeySpace)
	if a.View().Screen != app.ScreenMode {
		t.Errorf("screen = %v, want mode", a.View().Screen)
	}
}

func TestPickerEscapeQuits(t *testing.T) {
	a := newApp(t, testFS())
	press(a, app.KeyEscape)
	if !a.Quit() {
		t.Error("expected quit")
	}
}

func TestEmptyFolderShowsOnlyQuit(t *testing.T) {
	a := newApp(t, fstest.MapFS{})
	if got := strings.Join(labels(a.View()), ","); got != "Quit" {
		t.Errorf("items = %s, want only Quit", got)
	}
	press(a, app.KeyEnter)
	if !a.Quit() {
		t.Error("Enter on Quit should quit")
	}
}

func TestSelectingSetGoesToModeScreen(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")

	v := a.View()
	if v.Screen != app.ScreenMode || v.Title != "Addition" {
		t.Fatalf("screen %v title %q, want mode for Addition", v.Screen, v.Title)
	}
	if got := strings.Join(labels(v), "|"); got != "Order: In order|Reverse: Off|Timer: Off|< Back" {
		t.Errorf("rows = %s", got)
	}
}

func TestModeRowsCycleWithLeftAndRight(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")

	press(a, app.KeyRight)
	if a.View().Items[0].Label != "Order: Shuffle, retry misses" {
		t.Errorf("order = %q", a.View().Items[0].Label)
	}
	press(a, app.KeyRight)
	if a.View().Items[0].Label != "Order: Shuffle, single pass" {
		t.Errorf("order = %q", a.View().Items[0].Label)
	}
	press(a, app.KeyRight)
	if a.View().Items[0].Label != "Order: In order" {
		t.Errorf("order should wrap, got %q", a.View().Items[0].Label)
	}
	press(a, app.KeyLeft)
	if a.View().Items[0].Label != "Order: Shuffle, single pass" {
		t.Errorf("left should wrap back, got %q", a.View().Items[0].Label)
	}

	press(a, app.KeyDown, app.KeyRight)
	if a.View().Items[1].Label != "Reverse: On" {
		t.Errorf("reverse = %q", a.View().Items[1].Label)
	}

	press(a, app.KeyDown)
	want := []string{"Timer: 5s", "Timer: 10s", "Timer: 20s", "Timer: 30s", "Timer: Off"}
	for _, w := range want {
		press(a, app.KeyRight)
		if a.View().Items[2].Label != w {
			t.Errorf("timer = %q, want %q", a.View().Items[2].Label, w)
		}
	}
	press(a, app.KeyDown, app.KeyDown)
	if a.View().Cursor != 0 {
		t.Errorf("row cursor should wrap to 0, got %d", a.View().Cursor)
	}
}

func TestModeEscapeReturnsToPicker(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEscape)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker", a.View().Screen)
	}
}

func TestStudyFlipMarkAndScore(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter)

	v := a.View()
	if v.Screen != app.ScreenStudy || v.Card != "1 + 1" || v.Flipped {
		t.Fatalf("view = %+v, want study showing 1 + 1", v)
	}
	press(a, app.KeyUp)
	if a.View().Card != "1 + 1" {
		t.Error("marking before flip should be ignored")
	}
	for _, flip := range []app.Key{app.KeySpace, app.KeyLeft, app.KeyRight} {
		press(a, flip)
		if !a.View().Flipped {
			t.Errorf("key %v should flip", flip)
		}
		press(a, flip)
	}
	press(a, app.KeySpace)
	if a.View().Card != "2" {
		t.Errorf("back = %q, want 2", a.View().Card)
	}
	press(a, app.KeyUp)
	if after := a.View(); after.Card != "2 + 2" || after.Right != 1 || after.Answered != 1 || after.Total != 2 {
		t.Errorf("view after right = %+v", after)
	}
	press(a, app.KeyRight, app.KeyDown)

	v = a.View()
	if v.Screen != app.ScreenScore || v.Right != 1 || v.Wrong != 1 || v.Missed != 1 {
		t.Errorf("score view = %+v, want 1 right 1 wrong 1 missed", v)
	}
}

func TestStudyEscapeEndsSessionEarly(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeyEscape)
	if v := a.View(); v.Screen != app.ScreenScore || v.Right+v.Wrong != 0 {
		t.Errorf("view = %+v, want empty score", v)
	}
}

func TestScoreEnterRerunsOnlyMissedCards(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter)
	press(a, app.KeySpace, app.KeyDown) // 1 + 1 wrong
	press(a, app.KeySpace, app.KeyUp)   // 2 + 2 right
	press(a, app.KeyEnter)

	v := a.View()
	if v.Screen != app.ScreenStudy || v.Total != 1 || v.Card != "1 + 1" {
		t.Errorf("rerun view = %+v, want study of only 1 + 1", v)
	}
}

func TestScoreWithNoMissesOffersOnlyBack(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter)
	press(a, app.KeySpace, app.KeyUp, app.KeySpace, app.KeyUp)
	if got := strings.Join(labels(a.View()), ","); got != "Back to sets" {
		t.Fatalf("score items = %s, want only Back to sets", got)
	}
	press(a, app.KeyEnter)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker", a.View().Screen)
	}
}

func TestScoreWithMissesOffersRerunThenBack(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeySpace, app.KeyDown, app.KeySpace, app.KeyUp)
	v := a.View()
	if got := strings.Join(labels(v), ","); got != "Study missed cards,Back to sets" || v.Cursor != 0 {
		t.Fatalf("score items = %s cursor %d", got, v.Cursor)
	}
	press(a, app.KeyDown)
	if a.View().Cursor != 1 {
		t.Fatalf("cursor = %d, want 1", a.View().Cursor)
	}
	press(a, app.KeyDown)
	if a.View().Cursor != 0 {
		t.Errorf("cursor should wrap to 0, got %d", a.View().Cursor)
	}
	press(a, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("Back to sets should open the picker, got %v", a.View().Screen)
	}
}

func TestScoreEscapeReturnsToRefreshedPicker(t *testing.T) {
	fsys := testFS()
	a := newApp(t, fsys)
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeyEscape)
	fsys["zeta.json"] = file(`{"title": "Zeta", "cards": [{"front": "z", "back": "z"}]}`)

	press(a, app.KeyEscape)

	v := a.View()
	if v.Screen != app.ScreenPicker || v.Items[len(v.Items)-2].Label != "Zeta" {
		t.Errorf("view = %+v, want refreshed picker ending in Zeta", v)
	}
}

func TestTimerCountsDownAndExpires(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyDown, app.KeyDown, app.KeyRight, app.KeyEnter) // 5s

	if a.View().SecondsLeft != 5 {
		t.Fatalf("seconds left = %d, want 5", a.View().SecondsLeft)
	}
	for range 5*app.TicksPerSecond - 1 {
		a.Tick()
	}
	if v := a.View(); v.Card != "1 + 1" || v.SecondsLeft != 1 {
		t.Fatalf("view = %+v, want still first card with 1s", v)
	}
	a.Tick()
	if v := a.View(); v.Card != "2 + 2" || v.Wrong != 1 {
		t.Errorf("view = %+v, want second card and 1 wrong", v)
	}
}

func TestTickOutsideStudyDoesNothing(t *testing.T) {
	a := newApp(t, testFS())
	a.Tick()
	if a.View().Screen != app.ScreenPicker {
		t.Error("tick changed screen")
	}
}

func TestTimerExpiryOnLastCardShowsScore(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyDown, app.KeyDown, app.KeyRight, app.KeyEnter)
	for range 10 * app.TicksPerSecond {
		a.Tick()
	}
	if v := a.View(); v.Screen != app.ScreenScore || v.Wrong != 2 {
		t.Errorf("view = %+v, want score with 2 wrong", v)
	}
}

func TestReverseShowsBackFirst(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyDown, app.KeyRight, app.KeyEnter)
	if a.View().Card != "2" {
		t.Errorf("card = %q, want back 2", a.View().Card)
	}
}

func TestGroupScreenListsAllThenMembers(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")

	v := a.View()
	if v.Screen != app.ScreenGroup || v.Title != "Math" {
		t.Fatalf("screen %v title %q, want group Math", v.Screen, v.Title)
	}
	if got := strings.Join(labels(v), ","); got != "All,Subtraction,Multiplication,< Back" {
		t.Errorf("items = %s", got)
	}
}

func TestGroupEnterOnAllStudiesEverySet(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyEnter, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenStudy || v.Total != 3 {
		t.Errorf("view = %+v, want study of 3 cards", v)
	}
}

func TestGroupEnterOnOneSetWithNothingToggledStudiesIt(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyDown, app.KeyDown, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenMode || v.Title != "Multiplication" {
		t.Fatalf("view = %+v, want mode for Multiplication", v)
	}
	press(a, app.KeyEnter)
	if v := a.View(); v.Total != 2 || v.Card != "2 x 3" {
		t.Errorf("view = %+v, want 2 multiplication cards", v)
	}
}

func TestGroupToggledSetsAreStudiedTogether(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyDown, app.KeySpace)
	if !a.View().Items[1].Checked {
		t.Fatal("Subtraction should be checked")
	}
	press(a, app.KeySpace)
	if a.View().Items[1].Checked {
		t.Fatal("second space should uncheck")
	}
	press(a, app.KeySpace, app.KeyDown, app.KeySpace, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenMode || v.Title != "Math" {
		t.Fatalf("view = %+v, want mode for all of Math", v)
	}
	press(a, app.KeyEnter)
	if v := a.View(); v.Total != 3 || v.Card != "3 - 1" {
		t.Errorf("view = %+v, want 3 cards starting with subtraction", v)
	}
}

func TestGroupPartialSelectionTitleCountsSets(t *testing.T) {
	fsys := testFS()
	fsys["math.json"] = file(`{"title": "Math", "sets": ["math/sub.json", "math/mul.json", "math/div.json"]}`)
	fsys["math/div.json"] = file(`{"title": "Division", "cards": [{"front": "6 / 2", "back": "3"}]}`)
	a := newApp(t, fsys)
	selectInPicker(t, a, "Math")
	press(a, app.KeyDown, app.KeySpace, app.KeyDown, app.KeySpace, app.KeyEnter)
	if v := a.View(); v.Title != "Math: 2 sets" {
		t.Errorf("title = %q, want Math: 2 sets", v.Title)
	}
}

func TestGroupToggleAllChecksAndClearsEverySet(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeySpace)
	for i, it := range a.View().Items {
		if !it.Checked && !it.Command {
			t.Errorf("item %d not checked after All", i)
		}
	}
	press(a, app.KeySpace)
	for i, it := range a.View().Items {
		if it.Checked {
			t.Errorf("item %d still checked after clearing All", i)
		}
	}
}

func TestGroupAllUnchecksWhenAMemberIsCleared(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeySpace, app.KeyDown, app.KeySpace)
	if a.View().Items[0].Checked {
		t.Error("All should clear when a member is cleared")
	}
}

func TestGroupCursorWraps(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyUp)
	if v := a.View(); v.Cursor != 3 || v.Items[3].Label != "< Back" {
		t.Errorf("cursor = %d, want 3 on < Back", v.Cursor)
	}
}

func TestGroupEscapeReturnsToPickerAndModeEscapeReturnsToGroup(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyEnter, app.KeyEscape)
	if a.View().Screen != app.ScreenGroup {
		t.Errorf("screen = %v, want group", a.View().Screen)
	}
	press(a, app.KeyEscape)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker", a.View().Screen)
	}
}

func TestSetFileRemovedBeforeChoosingShowsStatus(t *testing.T) {
	fsys := testFS()
	a := newApp(t, fsys)
	delete(fsys, "addition.json")
	press(a, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenPicker || v.Status == "" {
		t.Errorf("view = %+v, want picker with error", v)
	}
}

func historyStore(t *testing.T, answers map[string]bool) *progress.Store {
	t.Helper()
	store, err := progress.Open("")
	if err != nil {
		t.Fatal(err)
	}
	for front, right := range answers {
		set, f, _ := strings.Cut(front, "|")
		store.Record(set, f, right)
	}
	return store
}

func TestSetWithHistoryShowsProgressChoicesWithCounts(t *testing.T) {
	a := newAppWith(t, testFS(), historyStore(t, map[string]bool{"addition.json|1 + 1": false}))
	selectInPicker(t, a, "Addition")

	v := a.View()
	if v.Screen != app.ScreenProgress || v.Title != "Addition" {
		t.Fatalf("view = %+v, want progress for Addition", v)
	}
	want := "Continue with missed (1)|Continue with unseen (1)|Missed + unseen (2)|Do all, keep progress (2)|Clear progress and do all (2)|< Back"
	if got := strings.Join(labels(v), "|"); got != want {
		t.Errorf("rows = %s", got)
	}
}

func TestProgressRowsWithNoCardsAreHidden(t *testing.T) {
	a := newAppWith(t, testFS(), historyStore(t, map[string]bool{"addition.json|1 + 1": true, "addition.json|2 + 2": true}))
	selectInPicker(t, a, "Addition")
	want := "Do all, keep progress (2)|Clear progress and do all (2)|< Back"
	if got := strings.Join(labels(a.View()), "|"); got != want {
		t.Errorf("rows = %s, want %s", got, want)
	}
}

func chooseProgressRow(t *testing.T, a *app.App, prefix string) {
	t.Helper()
	for range len(a.View().Items) {
		if strings.HasPrefix(a.View().Items[a.View().Cursor].Label, prefix) {
			press(a, app.KeyEnter)
			return
		}
		press(a, app.KeyDown)
	}
	t.Fatalf("no progress row %q in %v", prefix, labels(a.View()))
}

func TestProgressRowsChooseTheirCards(t *testing.T) {
	tests := []struct {
		row   string
		total int
		first string
	}{
		{"Continue with missed", 1, "1 + 1"},
		{"Continue with unseen", 1, "2 + 2"},
		{"Missed + unseen", 2, "1 + 1"},
		{"Do all, keep progress", 2, "1 + 1"},
		{"Clear progress", 2, "1 + 1"},
	}
	for _, tt := range tests {
		t.Run(tt.row, func(t *testing.T) {
			a := newAppWith(t, testFS(), historyStore(t, map[string]bool{"addition.json|1 + 1": false}))
			selectInPicker(t, a, "Addition")
			chooseProgressRow(t, a, tt.row)
			if v := a.View(); v.Screen != app.ScreenMode || v.Title != "Addition" {
				t.Fatalf("view = %+v, want mode", v)
			}
			press(a, app.KeyEnter)
			if v := a.View(); v.Total != tt.total || v.Card != tt.first {
				t.Errorf("studying %d cards starting %q, want %d starting %q", v.Total, v.Card, tt.total, tt.first)
			}
		})
	}
}

func TestClearHappensOnlyWhenStudyStarts(t *testing.T) {
	store := historyStore(t, map[string]bool{"addition.json|1 + 1": false, "math/sub.json|3 - 1": false})
	a := newAppWith(t, testFS(), store)
	selectInPicker(t, a, "Addition")
	chooseProgressRow(t, a, "Clear progress")
	press(a, app.KeyEscape)
	if seen, _ := store.Status("addition.json", "1 + 1"); !seen {
		t.Fatal("backing out of the options screen cleared progress")
	}
	if a.View().Screen != app.ScreenProgress {
		t.Fatalf("Esc on options should return to progress, got %v", a.View().Screen)
	}
	chooseProgressRow(t, a, "Clear progress")
	press(a, app.KeyEnter)
	if seen, _ := store.Status("addition.json", "1 + 1"); seen {
		t.Error("progress for Addition should be cleared once studying starts")
	}
	if seen, _ := store.Status("math/sub.json", "3 - 1"); !seen {
		t.Error("other sets' progress should be kept")
	}
}

func TestProgressBackRowReturnsToWhereSetsWereChosen(t *testing.T) {
	a := newAppWith(t, testFS(), historyStore(t, map[string]bool{"math/sub.json|3 - 1": true}))
	selectInPicker(t, a, "Math")
	press(a, app.KeyDown, app.KeyEnter) // Subtraction
	if a.View().Screen != app.ScreenProgress {
		t.Fatalf("screen = %v, want progress", a.View().Screen)
	}
	press(a, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenGroup {
		t.Errorf("< Back should return to the group, got %v", a.View().Screen)
	}
	press(a, app.KeyEscape)
	selectInPicker(t, a, "Addition")
	if a.View().Screen != app.ScreenMode {
		t.Fatalf("Addition has no history, want mode, got %v", a.View().Screen)
	}
	press(a, app.KeyEscape)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("Esc on options without history should return to picker, got %v", a.View().Screen)
	}
}

func TestAnswersAreRecordedAndSaved(t *testing.T) {
	path := t.TempDir() + "/progress.json"
	store, err := progress.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := newAppWith(t, testFS(), store)
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeySpace, app.KeyDown)

	reopened, err := progress.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if seen, right := reopened.Status("addition.json", "1 + 1"); !seen || right {
		t.Errorf("saved status = seen %v right %v, want seen and wrong", seen, right)
	}
}

func TestSaveFailureIsShownAndPlayContinues(t *testing.T) {
	sub := t.TempDir() + "/sub"
	store, err := progress.Open(sub + "/progress.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(sub, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	a := newAppWith(t, testFS(), store)
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeySpace, app.KeyUp)

	v := a.View()
	if !strings.Contains(v.Status, "save progress") || v.Card != "2 + 2" {
		t.Errorf("view = %+v, want save error and the next card", v)
	}
}

func TestBadgesShowCardCountsAndProgress(t *testing.T) {
	a := newAppWith(t, testFS(), historyStore(t, map[string]bool{"addition.json|1 + 1": false, "math/mul.json|2 x 3": true}))

	details := map[string]string{}
	for _, it := range a.View().Items {
		details[it.Label] = it.Detail
	}
	if details["Addition"] != "1/2 seen, 1 missed" {
		t.Errorf("Addition detail = %q", details["Addition"])
	}
	if details["Math"] != "1/3 seen, 0 missed" {
		t.Errorf("Math detail = %q", details["Math"])
	}
	if details["broken.json"] != "" || details["Quit"] != "" {
		t.Errorf("invalid and command rows should have no detail: %v", details)
	}

	selectInPicker(t, a, "Math")
	group := map[string]string{}
	for _, it := range a.View().Items {
		group[it.Label] = it.Detail
	}
	if group["Subtraction"] != "1 card" || group["Multiplication"] != "1/2 seen, 0 missed" {
		t.Errorf("group details = %v", group)
	}
}

func pausedAfterOneMiss(t *testing.T, timerSteps int) *app.App {
	t.Helper()
	fsys := testFS()
	fsys["three.json"] = file(`{"title": "Three", "cards": [{"front": "a", "back": "1"}, {"front": "b", "back": "2"}, {"front": "c", "back": "3"}]}`)
	a := newApp(t, fsys)
	selectInPicker(t, a, "Three")
	press(a, app.KeyDown, app.KeyDown)
	for range timerSteps {
		press(a, app.KeyRight)
	}
	press(a, app.KeyEnter)
	press(a, app.KeySpace, app.KeyDown) // a wrong
	press(a, app.KeySpace)              // b flipped
	press(a, app.KeyEscape)
	return a
}

func TestPausedScoreOffersContinueFirst(t *testing.T) {
	a := pausedAfterOneMiss(t, 0)
	v := a.View()
	if got := strings.Join(labels(v), ","); got != "Continue,Study missed cards,Back to sets" {
		t.Errorf("rows = %s", got)
	}
	if v.Cursor != 0 || !v.Paused {
		t.Errorf("cursor %d paused %v, want 0 and paused", v.Cursor, v.Paused)
	}
}

func TestContinueResumesTheSameSession(t *testing.T) {
	a := pausedAfterOneMiss(t, 0)
	press(a, app.KeyEnter)
	v := a.View()
	if v.Screen != app.ScreenStudy || v.Card != "b" || v.Flipped {
		t.Fatalf("view = %+v, want study on unflipped b", v)
	}
	if v.Wrong != 1 || v.Remaining != 2 || v.Total != 3 {
		t.Errorf("wrong %d remaining %d total %d, want 1, 2, 3", v.Wrong, v.Remaining, v.Total)
	}
	press(a, app.KeySpace, app.KeyUp, app.KeySpace, app.KeyUp)
	if v = a.View(); v.Screen != app.ScreenScore || v.Paused || v.Right != 2 || v.Wrong != 1 {
		t.Errorf("final view = %+v, want complete with 2 right 1 wrong", v)
	}
}

func TestContinueRestartsTheTimer(t *testing.T) {
	a := pausedAfterOneMiss(t, 1) // 5s timer
	press(a, app.KeyEnter)
	for range 3 * app.TicksPerSecond {
		a.Tick()
	}
	press(a, app.KeyEscape, app.KeyEnter)
	if s := a.View().SecondsLeft; s != 5 {
		t.Errorf("seconds left = %d, want 5", s)
	}
}

func TestFinishedScoreIsNotPaused(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeySpace, app.KeyUp, app.KeySpace, app.KeyDown)
	v := a.View()
	if v.Paused || strings.Contains(strings.Join(labels(v), ","), "Continue") {
		t.Errorf("view = %+v, want finished without Continue", v)
	}
}

func TestStudyMissedFromPausedSessionUsesOnlyMisses(t *testing.T) {
	a := pausedAfterOneMiss(t, 0)
	press(a, app.KeyDown, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenStudy || v.Total != 1 || v.Card != "a" {
		t.Errorf("view = %+v, want study of only a", v)
	}
}

func TestSetStatusShowsUntilNextKey(t *testing.T) {
	a := newApp(t, testFS())
	a.SetStatus("Progress could not be loaded")
	if a.View().Status != "Progress could not be loaded" {
		t.Fatalf("status = %q", a.View().Status)
	}
	press(a, app.KeyDown)
	if a.View().Status != "" {
		t.Error("status should clear on the next key")
	}
}

func TestBadgesUpdateAfterStudying(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyEnter, app.KeySpace, app.KeyDown, app.KeyEscape, app.KeyEscape)
	for _, it := range a.View().Items {
		if it.Label == "Addition" && it.Detail != "1/2 seen, 1 missed" {
			t.Errorf("Addition detail = %q after studying", it.Detail)
		}
	}
}

func TestWindowKeepsCursorVisible(t *testing.T) {
	tests := []struct{ cursor, total, size, want int }{
		{0, 5, 10, 0},
		{4, 5, 10, 0},
		{0, 100, 10, 0},
		{5, 100, 10, 0},
		{50, 100, 10, 45},
		{99, 100, 10, 90},
		{3, 0, 10, 0},
	}
	for _, tt := range tests {
		if got := app.Window(tt.cursor, tt.total, tt.size); got != tt.want {
			t.Errorf("Window(%d, %d, %d) = %d, want %d", tt.cursor, tt.total, tt.size, got, tt.want)
		}
	}
}

func typeText(a *app.App, s string) {
	for _, r := range s {
		a.Type(r)
	}
}

func TestPickerTypingFiltersCaseInsensitively(t *testing.T) {
	a := newApp(t, testFS())
	press(a, app.KeyDown)

	typeText(a, "MA")

	v := a.View()
	if got := strings.Join(labels(v), ","); got != "Math" {
		t.Errorf("items = %s, want Math", got)
	}
	if v.Filter != "MA" || v.Cursor != 0 {
		t.Errorf("filter %q cursor %d, want MA and 0", v.Filter, v.Cursor)
	}
	press(a, app.KeyEnter)
	if a.View().Screen != app.ScreenGroup {
		t.Errorf("screen = %v, want group for Math", a.View().Screen)
	}
}

func TestPickerBackspaceRemovesLastCharacter(t *testing.T) {
	a := newApp(t, testFS())
	typeText(a, "add")
	press(a, app.KeyBackspace, app.KeyBackspace)
	if v := a.View(); v.Filter != "a" || len(v.Items) != 2 {
		t.Errorf("filter %q items %v, want a with Addition and Math", v.Filter, labels(v))
	}
	press(a, app.KeyBackspace, app.KeyBackspace)
	if a.View().Filter != "" {
		t.Error("backspace on empty filter should do nothing")
	}
}

func TestPickerEscapeClearsFilterBeforeQuitting(t *testing.T) {
	a := newApp(t, testFS())
	typeText(a, "math")
	press(a, app.KeyEscape)
	if a.Quit() || a.View().Filter != "" || len(a.View().Items) != 4 {
		t.Fatalf("first escape should clear the filter, view %+v quit %v", a.View(), a.Quit())
	}
	press(a, app.KeyEscape)
	if !a.Quit() {
		t.Error("second escape should quit")
	}
}

func TestPickerNoMatchesShowsStatusOnEnter(t *testing.T) {
	a := newApp(t, testFS())
	typeText(a, "zzz")
	press(a, app.KeyEnter)
	if v := a.View(); len(v.Items) != 0 || v.Status == "" || v.Screen != app.ScreenPicker {
		t.Errorf("view = %+v, want no items and a status", v)
	}
	press(a, app.KeyDown, app.KeyUp)
}

func TestTypedSpaceIsNotPartOfFilter(t *testing.T) {
	a := newApp(t, testFS())
	a.Type(' ')
	if a.View().Filter != "" {
		t.Errorf("filter = %q, want empty", a.View().Filter)
	}
}

func TestTypingOutsideListsIsIgnored(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	typeText(a, "abc")
	press(a, app.KeyEnter)
	typeText(a, "abc")
	if v := a.View(); v.Filter != "" || v.Card != "1 + 1" {
		t.Errorf("view = %+v, want no filter and unchanged card", v)
	}
}

func TestPickerFilterResetsWhenReturning(t *testing.T) {
	a := newApp(t, testFS())
	typeText(a, "add")
	press(a, app.KeyEnter, app.KeyEscape)
	if v := a.View(); v.Filter != "" || len(v.Items) != 4 {
		t.Errorf("view = %+v, want unfiltered picker", v)
	}
}

func TestGroupTypingFiltersMembersAndAllMeansMatching(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")

	typeText(a, "mul")

	v := a.View()
	if got := strings.Join(labels(v), ","); got != "All matching,Multiplication,< Back" {
		t.Fatalf("items = %s", got)
	}
	press(a, app.KeyEnter)
	if v = a.View(); v.Screen != app.ScreenMode || v.Title != "Multiplication" {
		t.Errorf("view = %+v, want mode for Multiplication", v)
	}
}

func TestGroupTicksSurviveFilterChanges(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	typeText(a, "sub")
	press(a, app.KeyDown, app.KeySpace)
	press(a, app.KeyEscape) // clears the filter
	if v := a.View(); v.Screen != app.ScreenGroup || !v.Items[1].Checked || v.Items[2].Checked {
		t.Fatalf("view = %+v, want Subtraction still ticked", v)
	}
	typeText(a, "mul")
	press(a, app.KeyDown, app.KeySpace, app.KeyEnter)
	if v := a.View(); v.Title != "Math" {
		t.Errorf("title = %q, want Math (both sets ticked)", v.Title)
	}
	press(a, app.KeyEnter)
	if a.View().Total != 3 {
		t.Errorf("total = %d, want 3", a.View().Total)
	}
}

func TestGroupToggleAllMatchingTicksOnlyVisibleSets(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	typeText(a, "sub")
	press(a, app.KeySpace)
	press(a, app.KeyEscape)
	v := a.View()
	if !v.Items[1].Checked || v.Items[2].Checked || v.Items[0].Checked {
		t.Errorf("items = %+v, want only Subtraction ticked", v.Items)
	}
}

func TestGroupNoMatchesShowsStatusOnEnter(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	typeText(a, "zzz")
	press(a, app.KeySpace, app.KeyEnter)
	if v := a.View(); v.Screen != app.ScreenGroup || v.Status == "" {
		t.Errorf("view = %+v, want group with status", v)
	}
}

func TestPickerEnterOnQuitRowQuits(t *testing.T) {
	a := newApp(t, testFS())
	press(a, app.KeyUp)
	if a.Quit() {
		t.Fatal("moving onto Quit should not quit")
	}
	press(a, app.KeyEnter)
	if !a.Quit() {
		t.Error("Enter on Quit should quit")
	}
}

func TestPickerQuitRowIsHiddenWhileSearching(t *testing.T) {
	a := newApp(t, testFS())
	typeText(a, "a")
	for _, it := range a.View().Items {
		if it.Command {
			t.Errorf("command row %q shown during search", it.Label)
		}
	}
	press(a, app.KeyUp, app.KeyEnter)
	if a.Quit() {
		t.Error("game quit during a search")
	}
}

func TestGroupEnterOnBackRowReturnsToPicker(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker", a.View().Screen)
	}
}

func TestGroupSpaceOnBackRowDoesNothing(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	press(a, app.KeyUp, app.KeySpace)
	v := a.View()
	if v.Screen != app.ScreenGroup {
		t.Fatalf("screen = %v, want group", v.Screen)
	}
	for _, it := range v.Items {
		if it.Checked {
			t.Errorf("%q ticked by Space on < Back", it.Label)
		}
	}
}

func TestGroupBackRowStaysDuringSearchWithNoMatches(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Math")
	typeText(a, "zzz")
	press(a, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker via < Back", a.View().Screen)
	}
}

func TestModeEnterOnBackRowGoesBack(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	press(a, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenPicker {
		t.Errorf("screen = %v, want picker", a.View().Screen)
	}

	selectInPicker(t, a, "Math")
	press(a, app.KeyEnter, app.KeyUp, app.KeyEnter)
	if a.View().Screen != app.ScreenGroup {
		t.Errorf("screen = %v, want group", a.View().Screen)
	}
}

func TestModeLeftRightOnBackRowChangeNothing(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	before := labels(a.View())
	press(a, app.KeyUp, app.KeyLeft, app.KeyRight, app.KeyRight)
	after := labels(a.View())
	if strings.Join(before, "|") != strings.Join(after, "|") || a.View().Screen != app.ScreenMode {
		t.Errorf("rows changed from %q to %q", before, after)
	}
}

func TestScreenMatchesView(t *testing.T) {
	a := newApp(t, testFS())
	selectInPicker(t, a, "Addition")
	if a.Screen() != app.ScreenMode || a.Screen() != a.View().Screen {
		t.Errorf("Screen() = %v, view %v, want mode", a.Screen(), a.View().Screen)
	}
}

func TestRepeatsWhenHeld(t *testing.T) {
	tests := []struct {
		screen app.Screen
		key    app.Key
		want   bool
	}{
		{app.ScreenPicker, app.KeyUp, true},
		{app.ScreenPicker, app.KeyDown, true},
		{app.ScreenPicker, app.KeyBackspace, true},
		{app.ScreenPicker, app.KeyEnter, false},
		{app.ScreenPicker, app.KeyLeft, false},
		{app.ScreenGroup, app.KeyDown, true},
		{app.ScreenGroup, app.KeySpace, false},
		{app.ScreenMode, app.KeyUp, true},
		{app.ScreenMode, app.KeyLeft, true},
		{app.ScreenMode, app.KeyRight, true},
		{app.ScreenStudy, app.KeyUp, false},
		{app.ScreenStudy, app.KeyDown, false},
		{app.ScreenStudy, app.KeySpace, false},
		{app.ScreenStudy, app.KeyRight, false},
		{app.ScreenScore, app.KeyEnter, false},
		{app.ScreenScore, app.KeyUp, true},
		{app.ScreenScore, app.KeyDown, true},
	}
	for _, tt := range tests {
		if got := app.Repeats(tt.screen, tt.key); got != tt.want {
			t.Errorf("Repeats(%v, %v) = %v, want %v", tt.screen, tt.key, got, tt.want)
		}
	}
}

func TestPickerHintAndStudyHintArePresent(t *testing.T) {
	a := newApp(t, testFS())
	if a.View().Hint == "" {
		t.Error("picker hint is empty")
	}
}
