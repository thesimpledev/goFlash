package acceptance_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/thesimpledev/goFlash/internal/deck"
)

const shippedCards = "../cards"

func TestShippedCardFilesAllLoad(t *testing.T) {
	fsys := os.DirFS(shippedCards)
	entries := deck.List(fsys)
	if len(entries) == 0 {
		t.Fatal("no shipped card files")
	}
	for _, e := range entries {
		if e.Err != nil {
			t.Errorf("%s: %v", e.Path, e.Err)
			continue
		}
		if e.Kind != deck.KindGroup {
			continue
		}
		group, err := deck.LoadGroup(fsys, e.Path)
		if err != nil {
			t.Errorf("%s: %v", e.Path, err)
			continue
		}
		for _, m := range group.Members {
			if _, err := deck.LoadSet(fsys, m.Path); err != nil {
				t.Errorf("%s: %v", m.Path, err)
			}
		}
	}
}

func TestShippedTopLevelIsMathAndGoStandardLibrary(t *testing.T) {
	var titles []string
	for _, e := range deck.List(os.DirFS(shippedCards)) {
		titles = append(titles, e.Title)
	}
	if strings.Join(titles, ",") != "Go Standard Library,Math" {
		t.Errorf("top level = %q", titles)
	}
}

func TestShippedMathCardsAreCorrect(t *testing.T) {
	fsys := os.DirFS(shippedCards)
	want := map[string]int{
		"math/addition.json":       169,
		"math/subtraction.json":    91,
		"math/multiplication.json": 169,
		"math/division.json":       156,
	}
	for file, count := range want {
		set, err := deck.LoadSet(fsys, file)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if len(set.Cards) != count {
			t.Errorf("%s has %d cards, want %d", file, len(set.Cards), count)
		}
		for _, c := range set.Cards {
			checkMathCard(t, file, c)
		}
	}
}

func checkMathCard(t *testing.T, file string, c deck.Card) {
	t.Helper()
	parts := strings.Fields(c.Front)
	if len(parts) != 3 {
		t.Errorf("%s: front %q is not 'a op b'", file, c.Front)
		return
	}
	a, errA := strconv.Atoi(parts[0])
	b, errB := strconv.Atoi(parts[2])
	answer, errC := strconv.Atoi(c.Back)
	if errA != nil || errB != nil || errC != nil {
		t.Errorf("%s: card %q = %q has a non-number", file, c.Front, c.Back)
		return
	}
	if a < 0 || a > 144 || b < 0 || b > 12 {
		t.Errorf("%s: card %q is outside the 0-12 tables", file, c.Front)
	}
	var got int
	switch parts[1] {
	case "+":
		got = a + b
	case "-":
		got = a - b
	case "×":
		got = a * b
	case "÷":
		if b == 0 || a%b != 0 {
			t.Errorf("%s: %q is not whole-number division", file, c.Front)
			return
		}
		got = a / b
	default:
		t.Errorf("%s: unknown operator in %q", file, c.Front)
		return
	}
	if got != answer || answer < 0 {
		t.Errorf("%s: %s = %d, card says %d", file, c.Front, got, answer)
	}
}

func TestShippedGoCardsShowSignatureAndSummary(t *testing.T) {
	set, err := deck.LoadSet(os.DirFS(shippedCards), "go-stdlib/strings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range set.Cards {
		if c.Front != "strings.Cut" {
			continue
		}
		if !strings.HasPrefix(c.Back, "func Cut(s, sep string) (before, after string, found bool)\n\n") {
			t.Errorf("strings.Cut back = %q", c.Back)
		}
		return
	}
	t.Error("no strings.Cut card")
}

func TestShippedGoCardsLeaveOutSyscallAndInternal(t *testing.T) {
	group, err := deck.LoadGroup(os.DirFS(shippedCards), "go-stdlib.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range group.Members {
		if m.Title == "syscall" || m.Title == "internal" || m.Title == "cmd" || m.Title == "vendor" {
			t.Errorf("unexpected package set %q", m.Title)
		}
		if strings.Contains(m.Title, "/") {
			t.Errorf("set %q should be a combined top-level set", m.Title)
		}
	}
	if len(group.Members) < 30 {
		t.Errorf("only %d package sets", len(group.Members))
	}
}

func TestShippedGoSubpackagesShareTheirTopLevelSet(t *testing.T) {
	set, err := deck.LoadSet(os.DirFS(shippedCards), "go-stdlib/crypto.json")
	if err != nil {
		t.Fatal(err)
	}
	fronts := map[string]bool{}
	for _, c := range set.Cards {
		fronts[c.Front] = true
		if strings.Contains(c.Front, "/internal/") || strings.HasPrefix(c.Front, "syscall") {
			t.Errorf("unexpected card %q", c.Front)
		}
	}
	for _, want := range []string{"crypto.RegisterHash", "crypto/sha256.Sum256", "crypto/aes.NewCipher"} {
		if !fronts[want] {
			t.Errorf("crypto set is missing %s", want)
		}
	}
}
