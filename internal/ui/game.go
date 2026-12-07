// Package ui draws the flash card game with Ebitengine and feeds keyboard
// input to the app state machine.
package ui

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/thesimpledev/goFlash/internal/app"
)

const (
	margin     = 40.0
	titleSize  = 34.0
	rowSize    = 26.0
	smallSize  = 18.0
	rowHeight  = 40.0
	listTop    = 110.0
	footerSize = 70.0
)

// Card text sizes, largest first; the largest that fits is used.
var cardSizes = []float64{48, 36, 28, 22, 18, 15}

var (
	colorBackground = color.RGBA{0x1e, 0x22, 0x2a, 0xff}
	colorText       = color.RGBA{0xe6, 0xe9, 0xef, 0xff}
	colorDim        = color.RGBA{0x9a, 0xa3, 0xb2, 0xff}
	colorHighlight  = color.RGBA{0x3b, 0x55, 0x8a, 0xff}
	colorError      = color.RGBA{0xf0, 0x6c, 0x6c, 0xff}
	colorRight      = color.RGBA{0x7c, 0xd3, 0x8c, 0xff}
	colorCardFront  = color.RGBA{0xf5, 0xf1, 0xe3, 0xff}
	colorCardBack   = color.RGBA{0xdc, 0xe9, 0xf7, 0xff}
	colorCardText   = color.RGBA{0x1e, 0x22, 0x2a, 0xff}
)

// Game is the Ebitengine game.
type Game struct {
	app     *app.App
	source  *text.GoTextFaceSource
	pressed []ebiten.Key
	typed   []rune
	width   int
	height  int
	// frame is the image being drawn during Draw.
	frame *ebiten.Image
}

// New creates the game for a.
func New(a *app.App) (*Game, error) {
	if a == nil {
		return nil, fmt.Errorf("ui.New: nil app")
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("load font: %w", err)
	}
	return &Game{app: a, source: source}, nil
}

// Update reads this frame's typing and key presses, repeating held keys, and
// advances the game one tick.
func (g *Game) Update() error {
	g.typed = ebiten.AppendInputChars(g.typed[:0])
	for _, r := range g.typed {
		g.app.Type(r)
	}
	g.pressed = inpututil.AppendPressedKeys(g.pressed[:0])
	for _, k := range g.pressed {
		key, ok := keyFor(k)
		if !ok {
			continue
		}
		if fires(inpututil.KeyPressDuration(k), app.Repeats(g.app.Screen(), key)) {
			g.app.Press(key)
		}
	}
	g.app.Tick()
	if g.app.Quit() {
		return ebiten.Termination
	}
	return nil
}

// Layout uses the window size as the screen size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.width, g.height = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}

// Draw renders the current screen.
func (g *Game) Draw(screen *ebiten.Image) {
	g.frame = screen
	screen.Fill(colorBackground)
	v := g.app.View()
	g.drawText(v.Title, titleSize, margin, margin, colorText)
	if v.Filter != "" {
		g.drawText("Search: "+v.Filter, rowSize, float64(g.width)/2, margin+6, colorRight)
	}
	switch v.Screen {
	case app.ScreenPicker, app.ScreenGroup, app.ScreenMode, app.ScreenProgress:
		g.drawList(screen, v)
	case app.ScreenStudy:
		g.drawStudy(screen, v)
	case app.ScreenScore:
		g.drawScore(screen, v)
	}
	g.drawFooter(screen, v)
}

func (g *Game) face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: g.source, Size: size}
}

// drawText draws s on the frame being drawn.
func (g *Game) drawText(s string, size, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(g.frame, s, g.face(size), op)
}

// drawCentered draws s centred on cx on the frame being drawn.
func (g *Game) drawCentered(s string, size, cx, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(cx, y)
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = text.AlignCenter
	text.Draw(g.frame, s, g.face(size), op)
}

func (g *Game) drawList(dst *ebiten.Image, v app.View) {
	top := listTop
	if v.Screen == app.ScreenPicker && !hasEntries(v.Items) {
		msg := "No card files found in the cards folder."
		if v.Filter != "" {
			msg = "No card sets match the search."
		}
		g.drawText(msg, rowSize, margin, top, colorDim)
		top += rowHeight
	}
	g.drawRows(dst, v, top, max(int((float64(g.height)-top-footerSize)/rowHeight), 1))
}

func hasEntries(items []app.Item) bool {
	for _, it := range items {
		if !it.Command {
			return true
		}
	}
	return false
}

func (g *Game) drawRows(dst *ebiten.Image, v app.View, top float64, rows int) {
	start := app.Window(v.Cursor, len(v.Items), rows)
	for i := start; i < min(start+rows, len(v.Items)); i++ {
		y := top + float64(i-start)*rowHeight
		if i == v.Cursor {
			vector.FillRect(dst, float32(margin-10), float32(y-4), float32(float64(g.width)-2*margin+20), float32(rowHeight-4), colorHighlight, false)
		}
		g.drawItem(dst, v.Screen, v.Items[i], y)
	}
	if start > 0 {
		g.drawText("^", smallSize, float64(g.width)-margin, top-24, colorDim)
	}
	if start+rows < len(v.Items) {
		g.drawText("v", smallSize, float64(g.width)-margin, top+float64(rows)*rowHeight-16, colorDim)
	}
}

func (g *Game) drawItem(dst *ebiten.Image, screen app.Screen, it app.Item, y float64) {
	label := it.Label
	switch {
	case it.Command:
		g.drawText(label, rowSize, margin, y, colorDim)
		return
	case screen == app.ScreenGroup && it.Checked:
		label = "[x]  " + label
	case screen == app.ScreenGroup:
		label = "[  ]  " + label
	case it.Group:
		label += "  >"
	}
	clr := color.Color(colorText)
	if it.Error != "" {
		clr = colorError
		label += "  (invalid)"
	}
	g.drawText(label, rowSize, margin, y, clr)
	if it.Detail != "" {
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(g.width)-margin, y+(rowSize-smallSize)/2)
		op.ColorScale.ScaleWithColor(colorDim)
		op.PrimaryAlign = text.AlignEnd
		text.Draw(dst, it.Detail, g.face(smallSize), op)
	}
}

func (g *Game) drawStudy(dst *ebiten.Image, v app.View) {
	status := fmt.Sprintf("Answered %d   Left %d   Right %d   Wrong %d", v.Answered, v.Remaining, v.Right, v.Wrong)
	g.drawText(status, smallSize, margin, margin+titleSize+12, colorDim)
	if v.SecondsLeft > 0 {
		g.drawText(fmt.Sprintf("%ds", v.SecondsLeft), titleSize, float64(g.width)-margin-70, margin, colorError)
	}
	x, y := margin, listTop
	w, h := float64(g.width)-2*margin, float64(g.height)-listTop-footerSize-10
	fill, side := colorCardFront, "front"
	if v.Flipped {
		fill, side = colorCardBack, "back"
	}
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), fill, true)
	g.drawText(side, smallSize, x+14, y+10, colorDim)
	g.drawCardText(v.Card, x+30, y+30, w-60, h-60)
}

func (g *Game) drawCardText(s string, x, y, w, h float64) {
	size, lines := g.fitText(s, w, h)
	lineHeight := size * 1.35
	top := y + (h-lineHeight*float64(len(lines)))/2
	for i, line := range lines {
		g.drawCentered(line, size, x+w/2, top+float64(i)*lineHeight, colorCardText)
	}
}

func (g *Game) fitText(s string, w, h float64) (float64, []string) {
	var lines []string
	for _, size := range cardSizes {
		face := g.face(size)
		lines = wrapText(s, w, func(t string) float64 { return text.AdvanceAt(t, len(t), face) })
		if float64(len(lines))*size*1.35 <= h {
			return size, lines
		}
	}
	return cardSizes[len(cardSizes)-1], lines
}

func (g *Game) drawScore(dst *ebiten.Image, v app.View) {
	cx := float64(g.width) / 2
	heading := "Session complete"
	if v.Paused {
		heading = "Session paused"
	}
	g.drawCentered(heading, titleSize, cx, listTop, colorText)
	g.drawCentered(fmt.Sprintf("Right %d", v.Right), 48, cx, listTop+60, colorRight)
	g.drawCentered(fmt.Sprintf("Wrong %d", v.Wrong), 48, cx, listTop+120, colorError)
	g.drawCentered(fmt.Sprintf("%d of %d cards answered", v.Right+v.Wrong, v.Total), rowSize, cx, listTop+190, colorDim)
	g.drawRows(dst, v, listTop+250, len(v.Items))
}

func (g *Game) drawFooter(dst *ebiten.Image, v app.View) {
	bottom := float64(g.height)
	if v.Status != "" {
		g.drawText(v.Status, smallSize, margin, bottom-footerSize+4, colorError)
	} else if v.Screen == app.ScreenPicker && v.Cursor < len(v.Items) && v.Items[v.Cursor].Error != "" {
		g.drawText(v.Items[v.Cursor].Error, smallSize, margin, bottom-footerSize+4, colorError)
	}
	g.drawText(v.Hint, smallSize, margin, bottom-margin, colorDim)
}
