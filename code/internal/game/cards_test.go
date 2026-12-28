package game

import (
	"encoding/json"
	"os"
	"testing"
)

// REQ-009-AC1: the deck has the 108 cards listed in deck.json.
func TestDeckHasThe108CardsOfTheReferenceDeck(t *testing.T) {
	raw, err := os.ReadFile("../../../knowledge-base/card-deck/deck.json")
	if err != nil {
		t.Fatalf("read deck.json: %v", err)
	}
	var ref struct {
		Total int `json:"total"`
		Cards []struct {
			ID    string  `json:"id"`
			Color *string `json:"color"`
			Value string  `json:"value"`
			Count int     `json:"count"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(raw, &ref); err != nil {
		t.Fatal(err)
	}
	deck := NewDeck()
	if len(deck) != ref.Total || ref.Total != DeckSize {
		t.Fatalf("deck has %d cards, deck.json total %d, DeckSize %d", len(deck), ref.Total, DeckSize)
	}
	got := map[Card]int{}
	for _, c := range deck {
		got[c]++
	}
	if len(got) != len(ref.Cards) {
		t.Fatalf("%d distinct cards, deck.json lists %d", len(got), len(ref.Cards))
	}
	for _, rc := range ref.Cards {
		c := Card(rc.ID)
		if got[c] != rc.Count {
			t.Errorf("%s: %d copies, want %d", c, got[c], rc.Count)
		}
		wantColor := Color("")
		if rc.Color != nil {
			wantColor = Color(*rc.Color)
		}
		if c.Color() != wantColor || c.Value() != rc.Value {
			t.Errorf("%s: color %q value %q, want %q %q", c, c.Color(), c.Value(), wantColor, rc.Value)
		}
		if !c.Valid() {
			t.Errorf("%s not valid", c)
		}
	}
}

// REQ-009-AC21: card points.
func TestEachCardIsWorthItsPoints(t *testing.T) {
	for c, want := range map[Card]int{
		"red-0": 0, "blue-7": 7, "green-9": 9, "yellow-skip": 20,
		"red-reverse": 20, "blue-draw-2": 20, Wild: 50, WildDrawFour: 50,
	} {
		if got := c.Points(); got != want {
			t.Errorf("%s: %d points, want %d", c, got, want)
		}
	}
}

func TestUnknownCardsAndColorsAreNotValid(t *testing.T) {
	for _, c := range []Card{"", "red", "red-10", "purple-1", "wild-draw-2", "RED-1"} {
		if c.Valid() {
			t.Errorf("%q should not be valid", c)
		}
	}
	for _, k := range []Color{"", "black", "Red"} {
		if k.Valid() {
			t.Errorf("%q should not be a valid color", k)
		}
	}
}

func TestShufflingNeverLosesACard(t *testing.T) {
	a, b := NewDeck(), NewDeck()
	Shuffle(a, seeded(1))
	Shuffle(b, seeded(1))
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("same seed gave different shuffles")
		}
	}
	count := map[Card]int{}
	for _, c := range a {
		count[c]++
	}
	for c, n := range copies() {
		if count[c] != n {
			t.Errorf("%s: %d after shuffle, want %d", c, count[c], n)
		}
	}
}

func TestRandomNumbersStayInRange(t *testing.T) {
	for range 200 {
		if v := CryptoRand.IntN(3); v < 0 || v >= 3 {
			t.Fatalf("IntN(3) = %d", v)
		}
	}
	d := NewDeck()
	Shuffle(d, CryptoRand)
	if len(d) != DeckSize {
		t.Fatal("shuffle lost cards")
	}
}
