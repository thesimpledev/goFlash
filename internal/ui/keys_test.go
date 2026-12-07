package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/thesimpledev/goFlash/internal/app"
)

func TestKeyForMapsGameKeys(t *testing.T) {
	tests := map[ebiten.Key]app.Key{
		ebiten.KeyArrowUp:    app.KeyUp,
		ebiten.KeyArrowDown:  app.KeyDown,
		ebiten.KeyArrowLeft:  app.KeyLeft,
		ebiten.KeyArrowRight: app.KeyRight,
		ebiten.KeySpace:      app.KeySpace,
		ebiten.KeyEnter:      app.KeyEnter,
		ebiten.KeyNumpadEnter: app.KeyEnter,
		ebiten.KeyEscape:     app.KeyEscape,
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
