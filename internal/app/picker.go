package app

import (
	"github.com/thesimpledev/goFlash/internal/deck"
)

func (a *App) showPicker() {
	a.entries = deck.List(a.fsys)
	a.pick = wrap(a.pick, len(a.entries))
	a.inGroup = false
	a.screen = ScreenPicker
}

func (a *App) pressPicker(k Key) {
	switch k {
	case KeyUp:
		a.pick = wrap(a.pick-1, len(a.entries))
	case KeyDown:
		a.pick = wrap(a.pick+1, len(a.entries))
	case KeyEnter, KeySpace:
		a.choosePickerEntry()
	case KeyEscape:
		a.quit = true
	}
}

func (a *App) choosePickerEntry() {
	if len(a.entries) == 0 {
		a.status = "No card files found in the cards folder."
		return
	}
	e := a.entries[a.pick]
	if e.Err != nil {
		a.status = e.Err.Error()
		return
	}
	if e.Kind == deck.KindSet {
		a.showMode([]string{e.Path}, e.Title)
		return
	}
	group, err := deck.LoadGroup(a.fsys, e.Path)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.showGroup(group)
}

func (a *App) pickerView() View {
	items := make([]Item, 0, len(a.entries))
	for _, e := range a.entries {
		it := Item{Label: e.Title, Group: e.Kind == deck.KindGroup}
		if e.Err != nil {
			it.Error = e.Err.Error()
		}
		items = append(items, it)
	}
	return View{
		Title:  "Choose a card set",
		Items:  items,
		Cursor: a.pick,
		Hint:   "Up/Down move   Enter select   Esc quit",
	}
}
