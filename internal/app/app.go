// Package app is the flash card game's screen state machine. It has no
// rendering or input library code: keys come in through Press and time
// through Tick, and View describes what to draw.
package app

import (
	"io/fs"
	"math/rand/v2"
	"strings"
	"unicode"

	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/progress"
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
	KeyBackspace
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
	ScreenProgress
)

// Item is one row of a list screen.
type Item struct {
	Label   string
	Checked bool
	Group   bool
	Error   string
	// Command marks a navigation row such as Quit or < Back.
	Command bool
	// Detail is extra text for the row, such as its progress.
	Detail string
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
	Filter      string
	// Paused marks a score screen reached with cards still left.
	Paused bool
}

// App is the game state.
type App struct {
	fsys   fs.FS
	rng    *rand.Rand
	store  *progress.Store
	screen Screen
	status string
	quit   bool
	filter string

	entries      []deck.Entry
	entryBadges  []string
	pick         int
	group        deck.Group
	memberBadges []string
	inGroup      bool
	groupCursor  int
	checked      []bool

	chosen         []string
	title          string
	viaProgress    bool
	progressRows   []progressRow
	progressCursor int

	studyCards   []deck.Card
	clearOnStart bool
	modeRow      int
	order        int
	reverse      bool
	timer        int

	sess        *session.Session
	scoreCursor int
}

// New creates the game over the card folder fsys. rng shuffles cards and
// store keeps each card's last answer.
func New(fsys fs.FS, rng *rand.Rand, store *progress.Store) *App {
	if fsys == nil || rng == nil || store == nil {
		panic("app.New: nil card folder, random source or progress store")
	}
	a := &App{fsys: fsys, rng: rng, store: store}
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
	case ScreenProgress:
		a.pressProgress(k)
	}
}

// Type adds a typed character to the search filter on the picker and group
// screens. Spaces are ignored because Space is a command key there.
func (a *App) Type(r rune) {
	if a.screen != ScreenPicker && a.screen != ScreenGroup {
		return
	}
	if r == ' ' || !unicode.IsPrint(r) {
		return
	}
	a.status = ""
	a.filter += string(r)
	a.pick, a.groupCursor = 0, 0
}

// editFilter handles the filter keys shared by the list screens. It reports
// whether the key was used.
func (a *App) editFilter(k Key) bool {
	switch {
	case k == KeyBackspace && a.filter != "":
		runes := []rune(a.filter)
		a.filter = string(runes[:len(runes)-1])
	case k == KeyEscape && a.filter != "":
		a.filter = ""
	default:
		return false
	}
	a.pick, a.groupCursor = 0, 0
	return true
}

func (a *App) matches(label string) bool {
	return strings.Contains(strings.ToLower(label), strings.ToLower(a.filter))
}

// Repeats reports whether holding key down on screen repeats it: list
// movement and filter editing repeat, commands and study keys do not.
func Repeats(screen Screen, key Key) bool {
	switch screen {
	case ScreenPicker, ScreenGroup:
		return key == KeyUp || key == KeyDown || key == KeyBackspace
	case ScreenScore, ScreenProgress:
		return key == KeyUp || key == KeyDown
	case ScreenMode:
		return key == KeyUp || key == KeyDown || key == KeyLeft || key == KeyRight
	default:
		return false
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

// SetStatus shows a message until the next key press.
func (a *App) SetStatus(msg string) { a.status = msg }

// Screen returns the current screen.
func (a *App) Screen() Screen { return a.screen }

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
	case ScreenProgress:
		v = a.progressView()
	}
	v.Screen = a.screen
	v.Status = a.status
	v.Filter = a.filter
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
