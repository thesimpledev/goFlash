// Package session runs one study session over a deck of cards.
package session

import (
	"errors"
	"math/rand/v2"

	"github.com/thesimpledev/goFlash/internal/deck"
)

// Errors returned by New.
var (
	ErrNoCards = errors.New("no cards to study")
	ErrNoRand  = errors.New("shuffled order needs a random source")
)

// Order is the order cards are studied in.
type Order int

// Study orders.
const (
	// InOrder shows every card once in file order.
	InOrder Order = iota
	// ShuffleRetry shuffles the cards and puts each wrong card back at the
	// end of the deck until every card has been marked right.
	ShuffleRetry
	// ShuffleOnce shows every card once in shuffled order.
	ShuffleOnce
)

// Options configure a session.
type Options struct {
	Order   Order
	Reverse bool
	// TimerTicks is the number of ticks allowed per card. Zero turns the
	// timer off.
	TimerTicks int
	// OnAnswer, when set, is called with each card as it is marked right
	// or wrong, including when its timer runs out.
	OnAnswer func(card deck.Card, right bool)
}

// Session is one study session. Scores count first attempts only.
type Session struct {
	cards     []deck.Card
	queue     []int
	attempted []bool
	missed    []int
	opts      Options
	flipped   bool
	ticksLeft int
	answered  int
	right     int
	wrong     int
}

// New starts a session over cards. rng is required for shuffled orders.
func New(cards []deck.Card, opts Options, rng *rand.Rand) (*Session, error) {
	if len(cards) == 0 {
		return nil, ErrNoCards
	}
	if opts.Order != InOrder && rng == nil {
		return nil, ErrNoRand
	}
	queue := make([]int, len(cards))
	for i := range queue {
		queue[i] = i
	}
	if opts.Order != InOrder {
		rng.Shuffle(len(queue), func(i, j int) { queue[i], queue[j] = queue[j], queue[i] })
	}
	return &Session{
		cards:     cards,
		queue:     queue,
		attempted: make([]bool, len(cards)),
		opts:      opts,
		ticksLeft: opts.TimerTicks,
	}, nil
}

// Card returns the current card, or the zero card when the session is done.
func (s *Session) Card() deck.Card {
	if s.Done() {
		return deck.Card{}
	}
	return s.cards[s.queue[0]]
}

// Shown returns the side of the current card that is facing up.
func (s *Session) Shown() string {
	c := s.Card()
	if s.flipped != s.opts.Reverse {
		return c.Back
	}
	return c.Front
}

// Flipped reports whether the current card has been turned over.
func (s *Session) Flipped() bool { return s.flipped }

// Flip turns the current card over.
func (s *Session) Flip() {
	if !s.Done() {
		s.flipped = !s.flipped
	}
}

// MarkRight records the flipped current card as right.
func (s *Session) MarkRight() {
	if s.flipped {
		s.mark(true)
	}
}

// MarkWrong records the flipped current card as wrong.
func (s *Session) MarkWrong() {
	if s.flipped {
		s.mark(false)
	}
}

// Tick advances the timer by one tick. When it runs out the current card is
// marked wrong.
func (s *Session) Tick() {
	if s.Done() || s.opts.TimerTicks == 0 {
		return
	}
	s.ticksLeft--
	if s.ticksLeft <= 0 {
		s.mark(false)
	}
}

// Resume picks a paused session back up: the current card is turned face
// down and its timer restarts in full.
func (s *Session) Resume() {
	if s.Done() {
		return
	}
	s.flipped = false
	s.ticksLeft = s.opts.TimerTicks
}

// TicksLeft returns the ticks left for the current card, zero with no timer.
func (s *Session) TicksLeft() int { return s.ticksLeft }

// Done reports whether every card has been studied.
func (s *Session) Done() bool { return len(s.queue) == 0 }

// Score returns the first-attempt right and wrong counts.
func (s *Session) Score() (right, wrong int) { return s.right, s.wrong }

// Missed returns each card marked wrong at least once, in order of first miss.
func (s *Session) Missed() []deck.Card {
	out := make([]deck.Card, 0, len(s.missed))
	for _, i := range s.missed {
		out = append(out, s.cards[i])
	}
	return out
}

// Answered returns how many answers have been given.
func (s *Session) Answered() int { return s.answered }

// Total returns the number of cards in the session.
func (s *Session) Total() int { return len(s.cards) }

// Remaining returns how many cards are still to be answered.
func (s *Session) Remaining() int { return len(s.queue) }

func (s *Session) mark(right bool) {
	if s.Done() {
		return
	}
	i := s.queue[0]
	s.queue = s.queue[1:]
	s.score(i, right)
	if s.opts.OnAnswer != nil {
		s.opts.OnAnswer(s.cards[i], right)
	}
	if !right && s.opts.Order == ShuffleRetry {
		s.queue = append(s.queue, i)
	}
	s.answered++
	s.flipped = false
	s.ticksLeft = s.opts.TimerTicks
}

func (s *Session) score(i int, right bool) {
	first := !s.attempted[i]
	s.attempted[i] = true
	if !right && first {
		s.missed = append(s.missed, i)
	}
	if !first {
		return
	}
	if right {
		s.right++
	} else {
		s.wrong++
	}
}
