package app

import (
	"github.com/thesimpledev/goFlash/internal/deck"
	"github.com/thesimpledev/goFlash/internal/session"
)

func (a *App) startSession(cards []deck.Card) {
	sess, err := session.New(cards, a.options(), a.rng)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.sess = sess
	a.screen = ScreenStudy
}

func (a *App) pressStudy(k Key) {
	switch k {
	case KeySpace, KeyLeft, KeyRight:
		a.sess.Flip()
	case KeyUp:
		a.sess.MarkRight()
	case KeyDown:
		a.sess.MarkWrong()
	case KeyEscape:
		a.showScore()
		return
	}
	a.checkDone()
}

func (a *App) checkDone() {
	if a.sess.Done() {
		a.showScore()
	}
}

func (a *App) showScore() {
	a.scoreCursor = 0
	a.screen = ScreenScore
}

// scoreRows lists the score menu: a rerun of missed cards when there are
// any, then a way back to the sets.
func (a *App) scoreRows() []Item {
	back := Item{Label: "Back to sets", Command: true}
	if len(a.sess.Missed()) == 0 {
		return []Item{back}
	}
	return []Item{{Label: "Study missed cards"}, back}
}

func (a *App) pressScore(k Key) {
	rows := a.scoreRows()
	switch k {
	case KeyUp:
		a.scoreCursor = wrap(a.scoreCursor-1, len(rows))
	case KeyDown:
		a.scoreCursor = wrap(a.scoreCursor+1, len(rows))
	case KeyEnter:
		if rows[a.scoreCursor].Command {
			a.showPicker()
		} else {
			a.startSession(a.sess.Missed())
		}
	case KeyEscape:
		a.showPicker()
	}
}

func (a *App) sessionView() View {
	right, wrong := a.sess.Score()
	return View{
		Title:     a.title,
		Answered:  a.sess.Answered(),
		Total:     a.sess.Total(),
		Remaining: a.sess.Remaining(),
		Right:     right,
		Wrong:     wrong,
		Missed:    len(a.sess.Missed()),
	}
}

func (a *App) studyView() View {
	v := a.sessionView()
	v.Card = a.sess.Shown()
	v.Flipped = a.sess.Flipped()
	v.SecondsLeft = (a.sess.TicksLeft() + TicksPerSecond - 1) / TicksPerSecond
	v.Hint = "Space/Left/Right flip   Up right   Down wrong   Esc finish"
	return v
}

func (a *App) scoreView() View {
	v := a.sessionView()
	v.Items = a.scoreRows()
	v.Cursor = a.scoreCursor
	v.Hint = "Up/Down choose   Enter select   Esc back to sets"
	return v
}
