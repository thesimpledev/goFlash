package app

import (
	"fmt"

	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/session"
)

var (
	orders      = []session.Order{session.InOrder, session.ShuffleRetry, session.ShuffleOnce}
	orderLabels = []string{"In order", "Shuffle, retry misses", "Shuffle, single pass"}
	timerSecs   = []int{0, 5, 10, 20, 30}
)

const (
	modeRows    = 4
	modeBackRow = 3
)

func (a *App) showMode(paths []string, title string) {
	a.chosen = paths
	a.title = title
	a.modeRow = 0
	a.screen = ScreenMode
}

func (a *App) pressMode(k Key) {
	switch k {
	case KeyUp:
		a.modeRow = wrap(a.modeRow-1, modeRows)
	case KeyDown:
		a.modeRow = wrap(a.modeRow+1, modeRows)
	case KeyLeft:
		a.changeMode(-1)
	case KeyRight:
		a.changeMode(1)
	case KeyEnter:
		if a.modeRow == modeBackRow {
			a.leaveMode()
		} else {
			a.startChosen()
		}
	case KeyEscape:
		a.leaveMode()
	}
}

// leaveMode returns to the group the sets came from, or to the picker.
func (a *App) leaveMode() {
	if a.inGroup {
		a.screen = ScreenGroup
	} else {
		a.showPicker()
	}
}

func (a *App) changeMode(step int) {
	switch a.modeRow {
	case 0:
		a.order = wrap(a.order+step, len(orders))
	case 1:
		a.reverse = !a.reverse
	case 2:
		a.timer = wrap(a.timer+step, len(timerSecs))
	}
}

func (a *App) options() session.Options {
	return session.Options{
		Order:      orders[a.order],
		Reverse:    a.reverse,
		TimerTicks: timerSecs[a.timer] * TicksPerSecond,
	}
}

func (a *App) startChosen() {
	cards, err := deck.LoadCards(a.fsys, a.chosen)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.startSession(cards)
}

func (a *App) modeView() View {
	reverse := "Off"
	if a.reverse {
		reverse = "On"
	}
	timer := "Off"
	if timerSecs[a.timer] > 0 {
		timer = fmt.Sprintf("%ds", timerSecs[a.timer])
	}
	return View{
		Title: a.title,
		Items: []Item{
			{Label: "Order: " + orderLabels[a.order]},
			{Label: "Reverse: " + reverse},
			{Label: "Timer: " + timer},
			{Label: "< Back", Command: true},
		},
		Cursor: a.modeRow,
		Hint:   "Up/Down choose   Left/Right change   Enter start or go back   Esc back",
	}
}
