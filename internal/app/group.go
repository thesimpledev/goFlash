package app

import (
	"fmt"

	"github.com/thesimpledev/goFlash/internal/deck"
)

func (a *App) showGroup(group deck.Group) {
	a.group = group
	a.inGroup = true
	a.groupCursor = 0
	a.checked = make([]bool, len(group.Members))
	a.screen = ScreenGroup
}

// rows is the number of group rows: All followed by each member.
func (a *App) groupRows() int { return len(a.group.Members) + 1 }

func (a *App) pressGroup(k Key) {
	switch k {
	case KeyUp:
		a.groupCursor = wrap(a.groupCursor-1, a.groupRows())
	case KeyDown:
		a.groupCursor = wrap(a.groupCursor+1, a.groupRows())
	case KeySpace:
		a.toggleGroupRow()
	case KeyEnter:
		a.startGroupSelection()
	case KeyEscape:
		a.showPicker()
	}
}

func (a *App) toggleGroupRow() {
	if a.groupCursor > 0 {
		a.checked[a.groupCursor-1] = !a.checked[a.groupCursor-1]
		return
	}
	all := !a.allChecked()
	for i := range a.checked {
		a.checked[i] = all
	}
}

func (a *App) allChecked() bool {
	for _, c := range a.checked {
		if !c {
			return false
		}
	}
	return true
}

func (a *App) startGroupSelection() {
	var paths []string
	for i, m := range a.group.Members {
		if a.checked[i] {
			paths = append(paths, m.Path)
		}
	}
	switch {
	case len(paths) > 0:
		a.showMode(paths, a.selectionTitle(paths))
	case a.groupCursor == 0:
		a.showMode(a.memberPaths(), a.group.Title)
	default:
		m := a.group.Members[a.groupCursor-1]
		a.showMode([]string{m.Path}, m.Title)
	}
}

func (a *App) memberPaths() []string {
	paths := make([]string, 0, len(a.group.Members))
	for _, m := range a.group.Members {
		paths = append(paths, m.Path)
	}
	return paths
}

func (a *App) selectionTitle(paths []string) string {
	switch len(paths) {
	case len(a.group.Members):
		return a.group.Title
	case 1:
		for _, m := range a.group.Members {
			if m.Path == paths[0] {
				return m.Title
			}
		}
	}
	return fmt.Sprintf("%s: %d sets", a.group.Title, len(paths))
}

func (a *App) groupView() View {
	items := make([]Item, 0, a.groupRows())
	items = append(items, Item{Label: "All", Checked: a.allChecked()})
	for i, m := range a.group.Members {
		items = append(items, Item{Label: m.Title, Checked: a.checked[i]})
	}
	return View{
		Title:  a.group.Title,
		Items:  items,
		Cursor: a.groupCursor,
		Hint:   "Up/Down move   Space toggle   Enter start   Esc back",
	}
}
