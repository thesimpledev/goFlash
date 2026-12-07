package app

import (
	"fmt"

	"github.com/thesimpledev/goFlash/internal/deck"
)

func (a *App) showGroup(group deck.Group) {
	a.group = group
	a.inGroup = true
	a.filter = ""
	a.groupCursor = 0
	a.checked = make([]bool, len(group.Members))
	a.memberBadges = make([]string, len(group.Members))
	for i, m := range group.Members {
		a.memberBadges[i] = a.memberBadge(m)
	}
	a.screen = ScreenGroup
}

// groupMatches returns the indexes of the members matching the filter.
func (a *App) groupMatches() []int {
	out := make([]int, 0, len(a.group.Members))
	for i, m := range a.group.Members {
		if a.matches(m.Title) {
			out = append(out, i)
		}
	}
	return out
}

func (a *App) pressGroup(k Key) {
	if a.editFilter(k) {
		return
	}
	backRow := len(a.groupMatches()) + 1
	switch {
	case k == KeyUp:
		a.groupCursor = wrap(a.groupCursor-1, backRow+1)
	case k == KeyDown:
		a.groupCursor = wrap(a.groupCursor+1, backRow+1)
	case k == KeyEscape, k == KeyEnter && a.groupCursor == backRow:
		a.showPicker()
	case k == KeySpace && a.groupCursor != backRow:
		a.toggleGroupRow()
	case k == KeyEnter:
		a.startGroupSelection()
	}
}

// toggleGroupRow ticks or clears the member under the cursor. On the All
// row it ticks every matching member, or clears them all if they are ticked.
func (a *App) toggleGroupRow() {
	matches := a.groupMatches()
	if a.groupCursor > 0 {
		i := matches[a.groupCursor-1]
		a.checked[i] = !a.checked[i]
		return
	}
	all := !a.allChecked(matches)
	for _, i := range matches {
		a.checked[i] = all
	}
}

func (a *App) allChecked(members []int) bool {
	for _, i := range members {
		if !a.checked[i] {
			return false
		}
	}
	return len(members) > 0
}

// startGroupSelection studies every ticked member, whether or not it matches
// the filter. With nothing ticked it studies the row under the cursor.
func (a *App) startGroupSelection() {
	var paths []string
	for i, m := range a.group.Members {
		if a.checked[i] {
			paths = append(paths, m.Path)
		}
	}
	matches := a.groupMatches()
	switch {
	case len(paths) > 0:
		a.chooseSets(paths, a.selectionTitle(paths))
	case len(matches) == 0:
		a.status = "No card sets match the search."
	case a.groupCursor == 0:
		a.chooseSets(a.memberPaths(matches), a.selectionTitle(a.memberPaths(matches)))
	default:
		m := a.group.Members[matches[a.groupCursor-1]]
		a.chooseSets([]string{m.Path}, m.Title)
	}
}

func (a *App) memberPaths(members []int) []string {
	paths := make([]string, 0, len(members))
	for _, i := range members {
		paths = append(paths, a.group.Members[i].Path)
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
	matches := a.groupMatches()
	all := "All"
	if a.filter != "" {
		all = "All matching"
	}
	items := make([]Item, 0, len(matches)+2)
	items = append(items, Item{Label: all, Checked: a.allChecked(matches)})
	for _, i := range matches {
		items = append(items, Item{Label: a.group.Members[i].Title, Checked: a.checked[i], Detail: a.memberBadges[i]})
	}
	items = append(items, Item{Label: "< Back", Command: true})
	return View{
		Title:  a.group.Title,
		Items:  items,
		Cursor: a.groupCursor,
		Hint:   "Type to search   Up/Down move   Space tick   Enter start or go back   Esc back",
	}
}
