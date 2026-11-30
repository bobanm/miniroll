// Package redblack implements the Red & Black card game and receipt replay.
package redblack

import (
	"fmt"
	"io"

	"miniroll/internal/fairness"
)

const deckSize = 52

// Color is the color used for a guess or determined by a card's suit.
type Color string

const (
	Red   Color = "red"
	Black Color = "black"
)

// Card identifies one card in a standard deck.
type Card struct {
	Rank string
	Suit string
}

// Color returns the color of the card's suit.
func (card Card) Color() Color {

	if card.Suit == "diamonds" || card.Suit == "hearts" {

		return Red
	}

	return Black
}

func (card Card) String() string {

	return card.Rank + " of " + card.Suit
}

// shuffleDeck builds a canonical deck and applies a Fisher–Yates shuffle using
// unbiased indexes from the supplied round stream.
func shuffleDeck(source io.Reader) ([]Card, error) {

	deck := make([]Card, 0, deckSize)
	for _, suit := range [...]string{"clubs", "diamonds", "hearts", "spades"} {
		for _, rank := range [...]string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"} {
			deck = append(deck, Card{Rank: rank, Suit: suit})
		}
	}

	for i := len(deck) - 1; i > 0; i-- {
		j, err := fairness.SampleUniform(source, uint64(i+1))
		if err != nil {

			return nil, fmt.Errorf("shuffle Red & Black deck: %w", err)
		}
		deck[i], deck[j] = deck[j], deck[i]
	}

	return deck, nil
}
