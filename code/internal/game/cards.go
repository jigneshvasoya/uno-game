package game

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
)

// Card is a card ID from knowledge-base/card-deck/deck.json, such as
// "red-7", "blue-draw-2", "wild" or "wild-draw-4". Copies of a card share
// one ID, because they are interchangeable.
type Card string

// Color is one of the four card colors.
type Color string

// The four colors, in the order deck.json lists them.
const (
	Red    Color = "red"
	Yellow Color = "yellow"
	Green  Color = "green"
	Blue   Color = "blue"
)

// Colors lists every color.
var Colors = []Color{Red, Yellow, Green, Blue}

// Card values that are not numbers.
const (
	ValueSkip         = "skip"
	ValueReverse      = "reverse"
	ValueDrawTwo      = "draw-2"
	ValueWild         = "wild"
	ValueWildDrawFour = "wild-draw-4"
)

// The two wild cards.
const (
	Wild         Card = "wild"
	WildDrawFour Card = "wild-draw-4"
)

// DeckSize is the number of cards in a full deck.
const DeckSize = 108

// Valid reports whether c is a known color.
func (c Color) Valid() bool {
	for _, k := range Colors {
		if c == k {
			return true
		}
	}
	return false
}

// Color returns the card's printed color, or "" for a wild card.
func (c Card) Color() Color {
	for _, k := range Colors {
		if strings.HasPrefix(string(c), string(k)+"-") {
			return k
		}
	}
	return ""
}

// Value returns the card's number or symbol, such as "7", "skip" or "wild".
func (c Card) Value() string {
	if k := c.Color(); k != "" {
		return strings.TrimPrefix(string(c), string(k)+"-")
	}
	return string(c)
}

// IsWild reports whether c is a Wild or a Wild Draw 4.
func (c Card) IsWild() bool { return c == Wild || c == WildDrawFour }

// Valid reports whether c is a card in the deck.
func (c Card) Valid() bool {
	_, ok := copies()[c]
	return ok
}

// Points is the card's value when scoring (REQ-009-AC21): number cards at
// face value, Draw 2, Reverse and Skip 20, Wild and Wild Draw 4 50.
func (c Card) Points() int {
	switch v := c.Value(); v {
	case ValueSkip, ValueReverse, ValueDrawTwo:
		return 20
	case ValueWild, ValueWildDrawFour:
		return 50
	default:
		n, _ := strconv.Atoi(v)
		return n
	}
}

// copies returns how many of each card a deck holds.
func copies() map[Card]int {
	m := make(map[Card]int, 54)
	for _, k := range Colors {
		m[Card(string(k)+"-0")] = 1
		for n := 1; n <= 9; n++ {
			m[Card(string(k)+"-"+strconv.Itoa(n))] = 2
		}
		for _, v := range []string{ValueSkip, ValueReverse, ValueDrawTwo} {
			m[Card(string(k)+"-"+v)] = 2
		}
	}
	m[Wild] = 4
	m[WildDrawFour] = 4
	return m
}

// NewDeck returns the 108 cards of a full deck, unshuffled.
func NewDeck() []Card {
	deck := make([]Card, 0, DeckSize)
	for _, k := range Colors {
		for _, v := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", ValueSkip, ValueReverse, ValueDrawTwo} {
			c := Card(string(k) + "-" + v)
			for range copies()[c] {
				deck = append(deck, c)
			}
		}
	}
	for range 4 {
		deck = append(deck, Wild, WildDrawFour)
	}
	return deck
}

// Rand is a source of random numbers. *math/rand/v2.Rand satisfies it, so
// tests can pass a seeded source; production uses CryptoRand.
type Rand interface {
	// IntN returns a number in [0, n). It panics if n <= 0.
	IntN(n int) int
}

// CryptoRand draws from crypto/rand, for real games.
var CryptoRand Rand = cryptoRand{}

type cryptoRand struct{}

func (cryptoRand) IntN(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic("game: crypto/rand failed: " + err.Error())
	}
	return int(v.Int64())
}

// Shuffle puts cards in random order.
func Shuffle(cards []Card, rnd Rand) {
	for i := len(cards) - 1; i > 0; i-- {
		j := rnd.IntN(i + 1)
		cards[i], cards[j] = cards[j], cards[i]
	}
}
