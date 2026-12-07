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
	"github.com/thesimpledev/goFlash/internal/progress"
	"github.com/thesimpledev/goFlash/internal/ui"
)

func main() {
	store, storeErr := progress.Open(progressPath())
	if storeErr != nil {
		store, _ = progress.Open("") // an empty path never reads a file, so it cannot fail
	}
	a := app.New(os.DirFS(cardsDir()), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), store) // #nosec G404 -- shuffles flash cards; no security depends on the order
	if storeErr != nil {
		a.SetStatus("Progress could not be loaded and will not be saved: " + storeErr.Error())
	}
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

// progressPath returns the progress file in the user's config folder, or ""
// to keep progress in memory when there is no config folder.
func progressPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "goFlash", "progress.json")
}
