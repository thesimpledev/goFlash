// Command goFlash is a flash card game. Card sets are JSON files in a cards
// folder beside the executable or in the current directory.
package main

import (
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/thesimpledev/goFlash/internal/app"
	"github.com/thesimpledev/goFlash/internal/ui"
)

func main() {
	a := app.New(os.DirFS(cardsDir()), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	game, err := ui.New(a)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("goFlash")
	ebiten.SetWindowSize(1024, 640)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err = ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

// cardsDir returns the cards folder beside the executable when there is one,
// and ./cards otherwise.
func cardsDir() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), "cards")
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			return dir
		}
	}
	return "cards"
}
