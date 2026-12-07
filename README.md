# goFlash

A flash card game for Linux and Windows, built with Go and Ebitengine.

## Download and run

1. Download the zip for your system from the
   [latest release](https://github.com/thesimpledev/goFlash/releases/latest):
   `goFlash-linux-amd64.zip`, `goFlash-linux-arm64.zip` or `goFlash-windows-amd64.zip`.
2. Unzip it. The `goFlash` folder holds the program and a `cards` folder.
3. Run `goFlash` (Linux) or `goFlash.exe` (Windows).

The game reads card sets from the `cards` folder beside the program, or from
`./cards` in the current directory.

## Keys

| Screen | Keys |
|--------|------|
| Set list | Type to search, Up/Down move (hold to scroll), Enter select, Backspace edit search, Esc clear search or quit |
| Group | Type to search, Up/Down move, Space tick a set (on "All", tick every shown set), Enter start, Esc clear search or go back |
| Study options | Up/Down choose a row, Left/Right change it, Enter start, Esc back |
| Study | Space, Left or Right flip the card, Up mark right, Down mark wrong, Esc finish |
| Score | Up/Down choose, Enter select: Continue (when the session was paused with Esc), Study missed cards, Back to sets. Esc back to the set list |

Every menu also has a `< Back` row (or `Quit` on the set list) so the game can
be used with only the arrow keys and Enter. `Quit` is hidden while a search is
active. The score screen offers "Study missed cards" and "Back to sets".

On the group screen, Enter with nothing ticked studies the highlighted row.
Ticks stay when the search changes.

### Study options

- **Order:** In order, Shuffle with missed cards retried until right, or
  Shuffle single pass.
- **Reverse:** show the back of each card first.
- **Timer:** Off, 5, 10, 20 or 30 seconds per card. A card that runs out of
  time counts as wrong.

Scores count each card's first answer.

### Progress

Every answer is saved as it is given, so quitting part way loses nothing. The
file lives in the user config folder: `~/.config/goFlash/progress.json` on
Linux and `%AppData%\goFlash\progress.json` on Windows. Each card keeps only its
last answer, so a missed card answered right later is no longer missed.

Lists show progress beside each set, such as `120/169 seen, 8 missed`. Choosing
sets with history first offers: Continue with missed, Continue with unseen,
Missed + unseen, Do all (keep progress), or Clear progress and do all. Clearing
only happens once studying starts.

## Card files

Every `.json` file directly inside `cards/` is listed in the game. Subfolders
are not listed, so moving a set file from a subfolder up into `cards/` makes it
its own entry.

A **set** holds cards:

```json
{
  "title": "Addition",
  "cards": [
    {"front": "2 + 3", "back": "5"}
  ]
}
```

A **group** links sets. Paths are relative to the group file. A group may only
link sets, not other groups.

```json
{
  "title": "Math",
  "sets": ["math/addition.json", "math/subtraction.json"]
}
```

A file with both `cards` and `sets`, neither, an empty list, an empty card side,
unknown fields or a broken link is shown as invalid with the reason.

## Shipped sets

- **Math:** addition, subtraction, multiplication and division over the 0 to 12
  tables.
- **Go Standard Library:** one card per exported top-level function, one set per
  top-level package path (all `crypto/...` packages are in `crypto`). Leaves out
  `internal`, `vendor`, `cmd` and `syscall`.

The shipped sets are generated:

```
go run ./cmd/gencards -goroot "$(go env GOROOT)" -out cards
```

## Building

Requires Go 1.27 or later. Dependencies are vendored.

```
go test ./...
go build -o goFlash .
```

Releases are built by GitHub Actions when a `v*` tag is pushed.

## License

MIT
