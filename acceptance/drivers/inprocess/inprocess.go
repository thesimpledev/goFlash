// Package inprocess drives the game's screen state machine directly, through
// the same Press and Tick entry points the Ebitengine layer uses.
package inprocess

import (
	"math/rand/v2"
	"os"

	"github.com/thesimpledev/goFlash/acceptance/dsl"
	"github.com/thesimpledev/goFlash/internal/app"
	"github.com/thesimpledev/goFlash/internal/progress"
)

var keys = map[string]app.Key{
	"up":        app.KeyUp,
	"down":      app.KeyDown,
	"left":      app.KeyLeft,
	"right":     app.KeyRight,
	"space":     app.KeySpace,
	"enter":     app.KeyEnter,
	"escape":    app.KeyEscape,
	"backspace": app.KeyBackspace,
}

var screens = map[app.Screen]string{
	app.ScreenPicker:   "picker",
	app.ScreenGroup:    "group",
	app.ScreenMode:     "mode",
	app.ScreenStudy:    "study",
	app.ScreenScore:    "score",
	app.ScreenProgress: "progress",
}

// Driver is the in-process driver.
type Driver struct {
	a *app.App
}

var _ dsl.Driver = (*Driver)(nil)

// Start opens the game on cardsDir, keeping progress in progressFile.
func (d *Driver) Start(cardsDir, progressFile string) {
	store, err := progress.Open(progressFile)
	if err != nil {
		panic("inprocess: " + err.Error())
	}
	d.a = app.New(os.DirFS(cardsDir), rand.New(rand.NewPCG(7, 11)), store) // #nosec G404 -- fixed seed so test runs are repeatable
}

// Press presses the named key.
func (d *Driver) Press(key string) {
	k, ok := keys[key]
	if !ok {
		panic("inprocess: unknown key " + key)
	}
	d.a.Press(k)
}

// Type types text.
func (d *Driver) Type(text string) {
	for _, r := range text {
		d.a.Type(r)
	}
}

// WaitSeconds lets the given number of seconds of ticks pass.
func (d *Driver) WaitSeconds(seconds int) {
	for range seconds * app.TicksPerSecond {
		d.a.Tick()
	}
}

// Screen names the current screen.
func (d *Driver) Screen() string { return screens[d.a.View().Screen] }

// Title is the screen title.
func (d *Driver) Title() string { return d.a.View().Title }

// Items are the list rows.
func (d *Driver) Items() []dsl.Item {
	v := d.a.View()
	items := make([]dsl.Item, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, dsl.Item{Label: it.Label, Checked: it.Checked, Invalid: it.Error != "", Detail: it.Detail})
	}
	return items
}

// Cursor is the highlighted row.
func (d *Driver) Cursor() int { return d.a.View().Cursor }

// Card is the text facing up.
func (d *Driver) Card() string { return d.a.View().Card }

// Score is the right and wrong count.
func (d *Driver) Score() (right, wrong int) {
	v := d.a.View()
	return v.Right, v.Wrong
}

// Total is the number of cards in the session.
func (d *Driver) Total() int { return d.a.View().Total }

// Status is the current problem message.
func (d *Driver) Status() string { return d.a.View().Status }

// Paused reports whether the score screen is for a session with cards left.
func (d *Driver) Paused() bool { return d.a.View().Paused }

// Quit reports whether the game asked to close.
func (d *Driver) Quit() bool { return d.a.Quit() }
