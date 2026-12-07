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
		a.screen = ScreenScore
		return
	}
	a.checkDone()
}

func (a *App) checkDone() {
	if a.sess.Done() {
		a.screen = ScreenScore
	}
}

func (a *App) pressScore(k Key) {
	switch k {
	case KeyEnter:
		if missed := a.sess.Missed(); len(missed) > 0 {
			a.startSession(missed)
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
	v.Hint = "Esc back to sets"
	if v.Missed > 0 {
		v.Hint = "Enter study missed cards   Esc back to sets"
	}
	return v
}
