package ui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/thesimpledev/goFlash/internal/app"
)

var keys = map[ebiten.Key]app.Key{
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

// Held keys repeat after repeatDelay ticks, then every repeatInterval ticks.
const (
	repeatDelay    = 18
	repeatInterval = 4
)

// fires reports whether a key held for ticks ticks acts this tick: always on
// the first tick, and at the repeat rate after the delay when it repeats.
func fires(ticks int, repeats bool) bool {
	if ticks == 1 {
		return true
	}
	return repeats && ticks >= repeatDelay && (ticks-repeatDelay)%repeatInterval == 0
}

// keyFor maps a keyboard key to a game key. Keys the game does not use
// report false.
func keyFor(k ebiten.Key) (app.Key, bool) {
	key, ok := keys[k]
	return key, ok
}

// wrapText breaks s into lines no wider than width, as measured by measure.
// Lines break between words; a word wider than width is split.
func wrapText(s string, width float64, measure func(string) float64) []string {
	var lines []string
	for para := range strings.SplitSeq(s, "\n") {
		lines = append(lines, wrapParagraph(para, width, measure)...)
	}
	return lines
}

func wrapParagraph(para string, width float64, measure func(string) float64) []string {
	words := strings.Fields(para)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	line := ""
	for _, word := range words {
		candidate := word
		if line != "" {
			candidate = line + " " + word
		}
		if measure(candidate) <= width {
			line = candidate
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
		pieces := splitWord(word, width, measure)
		lines = append(lines, pieces[:len(pieces)-1]...)
		line = pieces[len(pieces)-1]
	}
	return append(lines, line)
}

func splitWord(word string, width float64, measure func(string) float64) []string {
	var pieces []string
	runes := []rune(word)
	start := 0
	for i := 1; i <= len(runes); i++ {
		if measure(string(runes[start:i])) > width && i-1 > start {
			pieces = append(pieces, string(runes[start:i-1]))
			start = i - 1
		}
	}
	return append(pieces, string(runes[start:]))
}
