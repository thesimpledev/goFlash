package app

import (
	"github.com/thesimpledev/goFlash/internal/deck"
)

func (a *App) showPicker() {
	a.entries = deck.List(a.fsys)
	a.entryBadges = make([]string, len(a.entries))
	for i, e := range a.entries {
		a.entryBadges[i] = a.entryBadge(e)
	}
	a.filter = ""
	a.pick = wrap(a.pick, len(a.entries)+1)
	a.inGroup = false
	a.screen = ScreenPicker
}

// pickerMatches returns the indexes of the entries matching the filter.
func (a *App) pickerMatches() []int {
	out := make([]int, 0, len(a.entries))
	for i, e := range a.entries {
		if a.matches(e.Title) {
			out = append(out, i)
		}
	}
	return out
}

// pickerRows counts the matching entries plus the Quit row, which is hidden
// while searching so a stray Enter cannot close the game.
func (a *App) pickerRows() int {
	n := len(a.pickerMatches())
	if a.filter == "" {
		n++
	}
	return n
}

func (a *App) pressPicker(k Key) {
	if a.editFilter(k) {
		return
	}
	n := a.pickerRows()
	switch k {
	case KeyUp:
		a.pick = wrap(a.pick-1, n)
	case KeyDown:
		a.pick = wrap(a.pick+1, n)
	case KeyEnter, KeySpace:
		a.choosePickerEntry()
	case KeyEscape:
		a.quit = true
	}
}

func (a *App) choosePickerEntry() {
	matches := a.pickerMatches()
	if a.pick >= len(matches) {
		if a.filter == "" {
			a.quit = true
		} else {
			a.status = "No card sets match the search."
		}
		return
	}
	e := a.entries[matches[a.pick]]
	if e.Err != nil {
		a.status = e.Err.Error()
		return
	}
	if e.Kind == deck.KindSet {
		a.chooseSets([]string{e.Path}, e.Title)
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
	matches := a.pickerMatches()
	items := make([]Item, 0, len(matches))
	for _, i := range matches {
		e := a.entries[i]
		it := Item{Label: e.Title, Group: e.Kind == deck.KindGroup, Detail: a.entryBadges[i]}
		if e.Err != nil {
			it.Error = e.Err.Error()
		}
		items = append(items, it)
	}
	if a.filter == "" {
		items = append(items, Item{Label: "Quit", Command: true})
	}
	return View{
		Title:  "Choose a card set",
		Items:  items,
		Cursor: a.pick,
		Hint:   "Type to search   Up/Down move   Enter select   Esc quit",
	}
}
