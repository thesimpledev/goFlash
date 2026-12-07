package app

import (
	"fmt"

	"github.com/thesimpledev/goFlash/internal/deck"
)

// progressRow is one choice on the progress screen.
type progressRow struct {
	label string
	cards []deck.Card
	clear bool
}

// chooseSets loads the cards of the chosen sets and opens the progress
// screen when any of them has history, or the study options otherwise.
func (a *App) chooseSets(paths []string, title string) {
	cards, err := deck.LoadCards(a.fsys, paths)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.chosen = paths
	a.title = title
	if seen, _ := a.store.Counts(cards); seen == 0 {
		a.viaProgress = false
		a.showMode(cards, false)
		return
	}
	a.viaProgress = true
	a.progressRows = a.buildProgressRows(cards)
	a.progressCursor = 0
	a.screen = ScreenProgress
}

func (a *App) buildProgressRows(cards []deck.Card) []progressRow {
	var missed, unseen, either []deck.Card
	for _, c := range cards {
		seen, right := a.store.Status(c.Set, c.Front)
		switch {
		case !seen:
			unseen = append(unseen, c)
			either = append(either, c)
		case !right:
			missed = append(missed, c)
			either = append(either, c)
		}
	}
	candidates := []progressRow{
		{label: "Continue with missed", cards: missed},
		{label: "Continue with unseen", cards: unseen},
		{label: "Missed + unseen", cards: either},
		{label: "Do all, keep progress", cards: cards},
		{label: "Clear progress and do all", cards: cards, clear: true},
	}
	rows := make([]progressRow, 0, len(candidates))
	for _, r := range candidates {
		if len(r.cards) > 0 {
			rows = append(rows, r)
		}
	}
	return rows
}

func (a *App) pressProgress(k Key) {
	backRow := len(a.progressRows)
	switch {
	case k == KeyUp:
		a.progressCursor = wrap(a.progressCursor-1, backRow+1)
	case k == KeyDown:
		a.progressCursor = wrap(a.progressCursor+1, backRow+1)
	case k == KeyEscape, k == KeyEnter && a.progressCursor == backRow:
		a.leaveSelection()
	case k == KeyEnter:
		row := a.progressRows[a.progressCursor]
		a.showMode(row.cards, row.clear)
	}
}

func (a *App) progressView() View {
	items := make([]Item, 0, len(a.progressRows)+1)
	for _, r := range a.progressRows {
		items = append(items, Item{Label: fmt.Sprintf("%s (%d)", r.label, len(r.cards))})
	}
	items = append(items, Item{Label: "< Back", Command: true})
	return View{
		Title:  a.title,
		Items:  items,
		Cursor: a.progressCursor,
		Hint:   "Up/Down choose   Enter select   Esc back",
	}
}

// recordAnswer saves each answer as it is given.
func (a *App) recordAnswer(c deck.Card, right bool) {
	a.store.Record(c.Set, c.Front, right)
	a.saveProgress()
}

func (a *App) saveProgress() {
	if err := a.store.Save(); err != nil {
		a.status = "Could not save progress: " + err.Error()
	}
}

// badge describes the progress on cards, such as "120/169 seen, 8 missed".
func (a *App) badge(cards []deck.Card) string {
	seen, missed := a.store.Counts(cards)
	switch {
	case seen > 0:
		return fmt.Sprintf("%d/%d seen, %d missed", seen, len(cards), missed)
	case len(cards) == 1:
		return "1 card"
	default:
		return fmt.Sprintf("%d cards", len(cards))
	}
}

// entryBadge describes a picker entry, totalling a group's sets. Invalid
// entries have no badge.
func (a *App) entryBadge(e deck.Entry) string {
	if e.Err != nil {
		return ""
	}
	paths := []string{e.Path}
	if e.Kind == deck.KindGroup {
		group, err := deck.LoadGroup(a.fsys, e.Path)
		if err != nil {
			return ""
		}
		paths = make([]string, 0, len(group.Members))
		for _, m := range group.Members {
			paths = append(paths, m.Path)
		}
	}
	cards, err := deck.LoadCards(a.fsys, paths)
	if err != nil {
		return ""
	}
	return a.badge(cards)
}

func (a *App) memberBadge(m deck.Member) string {
	set, err := deck.LoadSet(a.fsys, m.Path)
	if err != nil {
		return ""
	}
	return a.badge(set.Cards)
}
