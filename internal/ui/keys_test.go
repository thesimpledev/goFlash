package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/thesimpledev/goFlash/internal/app"
)

func TestKeyForMapsGameKeys(t *testing.T) {
	tests := map[ebiten.Key]app.Key{
		ebiten.KeyArrowUp:     app.KeyUp,
		ebiten.KeyArrowDown:   app.KeyDown,
		ebiten.KeyArrowLeft:   app.KeyLeft,
		ebiten.KeyArrowRight:  app.KeyRight,
		ebiten.KeySpace:       app.KeySpace,
		ebiten.KeyEnter:       app.KeyEnter,
		ebiten.KeyNumpadEnter: app.KeyEnter,
		ebiten.KeyEscape:      app.KeyEscape,
		ebiten.KeyBackspace:   app.KeyBackspace,
	}
	for in, want := range tests {
		got, ok := keyFor(in)
		if !ok || got != want {
			t.Errorf("keyFor(%v) = %v, %v; want %v, true", in, got, ok, want)
		}
	}
}

func TestKeyForIgnoresOtherKeys(t *testing.T) {
	for _, k := range []ebiten.Key{ebiten.KeyA, ebiten.KeyTab, ebiten.KeyShiftLeft} {
		if _, ok := keyFor(k); ok {
			t.Errorf("keyFor(%v) should be ignored", k)
		}
	}
}

func TestFiresOnPressThenRepeatsAfterDelay(t *testing.T) {
	var fired []int
	for ticks := 1; ticks <= repeatDelay+3*repeatInterval; ticks++ {
		if fires(ticks, true) {
			fired = append(fired, ticks)
		}
	}
	want := []int{1, repeatDelay, repeatDelay + repeatInterval, repeatDelay + 2*repeatInterval, repeatDelay + 3*repeatInterval}
	if len(fired) != len(want) {
		t.Fatalf("fired at %v, want %v", fired, want)
	}
	for i := range want {
		if fired[i] != want[i] {
			t.Errorf("fired at %v, want %v", fired, want)
			break
		}
	}
}

func TestFiresOnlyOnPressWhenKeyDoesNotRepeat(t *testing.T) {
	for ticks := 1; ticks <= 120; ticks++ {
		if got := fires(ticks, false); got != (ticks == 1) {
			t.Errorf("fires(%d, false) = %v", ticks, got)
		}
	}
}

func TestRepeatRateIsReasonable(t *testing.T) {
	if repeatDelay < 12 || repeatDelay > 30 {
		t.Errorf("repeat delay %d ticks, want 0.2 to 0.5 seconds", repeatDelay)
	}
	if perSecond := app.TicksPerSecond / repeatInterval; perSecond < 10 || perSecond > 30 {
		t.Errorf("repeat rate %d per second, want 10 to 30", perSecond)
	}
}

func TestWrapTextBreaksOnWordsWithinWidth(t *testing.T) {
	measure := func(s string) float64 { return float64(len(s)) }

	got := wrapText("the quick brown fox\njumps", 10, measure)

	want := []string{"the quick", "brown fox", "jumps"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWrapTextSplitsWordsLongerThanWidth(t *testing.T) {
	measure := func(s string) float64 { return float64(len(s)) }

	got := wrapText("abcdefghij", 4, measure)

	want := []string{"abcd", "efgh", "ij"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWrapTextKeepsBlankLines(t *testing.T) {
	measure := func(s string) float64 { return float64(len(s)) }
	got := wrapText("a\n\nb", 10, measure)
	if len(got) != 3 || got[1] != "" {
		t.Errorf("got %q, want a, blank, b", got)
	}
}
