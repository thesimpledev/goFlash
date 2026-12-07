// Package app is the flash card game's screen state machine. It has no
// rendering or input library code: keys come in through Press and time
// through Tick, and View describes what to draw.
package app

import (
	"io/fs"
	"math/rand/v2"

	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/session"
)

// TicksPerSecond is the number of Tick calls in one second.
const TicksPerSecond = 60

// Key is a game input.
type Key int

// Keys the game responds to.
const (
	KeyUp Key = iota
	KeyDown
	KeyLeft
	KeyRight
	KeySpace
	KeyEnter
	KeyEscape
)

// Screen identifies what is on screen.
type Screen int

// Screens.
const (
	ScreenPicker Screen = iota
	ScreenGroup
	ScreenMode
	ScreenStudy
	ScreenScore
)

// Item is one row of a list screen.
type Item struct {
	Label   string
	Checked bool
	Group   bool
	Error   string
}

// View describes the current screen.
type View struct {
	Screen      Screen
	Title       string
	Items       []Item
	Cursor      int
	Card        string
	Flipped     bool
	Answered    int
	Total       int
	Remaining   int
	Right       int
	Wrong       int
	Missed      int
	SecondsLeft int
	Hint        string
	Status      string
}

// App is the game state.
type App struct {
	fsys   fs.FS
	rng    *rand.Rand
	screen Screen
	status string
	quit   bool

	entries []deck.Entry
	pick    int

	group       deck.Group
	inGroup     bool
	groupCursor int
	checked     []bool

	chosen  []string
	title   string
	modeRow int
	order   int
	reverse bool
	timer   int

	sess *session.Session
}

// New creates the game over the card folder fsys. rng shuffles cards.
func New(fsys fs.FS, rng *rand.Rand) *App {
	if fsys == nil || rng == nil {
		panic("app.New: nil card folder or random source")
	}
	a := &App{fsys: fsys, rng: rng}
	a.showPicker()
	return a
}

// Press handles one key press.
func (a *App) Press(k Key) {
	a.status = ""
	switch a.screen {
	case ScreenPicker:
		a.pressPicker(k)
	case ScreenGroup:
		a.pressGroup(k)
	case ScreenMode:
		a.pressMode(k)
	case ScreenStudy:
		a.pressStudy(k)
	case ScreenScore:
		a.pressScore(k)
	}
}

// Tick advances time by one tick.
func (a *App) Tick() {
	if a.screen != ScreenStudy {
		return
	}
	a.sess.Tick()
	a.checkDone()
}

// Quit reports whether the player asked to leave the game.
func (a *App) Quit() bool { return a.quit }

// View describes the current screen.
func (a *App) View() View {
	var v View
	switch a.screen {
	case ScreenPicker:
		v = a.pickerView()
	case ScreenGroup:
		v = a.groupView()
	case ScreenMode:
		v = a.modeView()
	case ScreenStudy:
		v = a.studyView()
	case ScreenScore:
		v = a.scoreView()
	}
	v.Screen = a.screen
	v.Status = a.status
	return v
}

// Window returns the first row to draw so that a list of total rows shown
// size at a time keeps cursor visible, near the middle where possible.
func Window(cursor, total, size int) int {
	if total <= size {
		return 0
	}
	return min(max(cursor-size/2, 0), total-size)
}

func wrap(i, n int) int {
	if n == 0 {
		return 0
	}
	return (i%n + n) % n
}
